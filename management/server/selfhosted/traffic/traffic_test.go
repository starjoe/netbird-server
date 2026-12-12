package traffic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	flow "github.com/netbirdio/netbird/flow/proto"
	"github.com/netbirdio/netbird/management/server/activity"
	auditstore "github.com/netbirdio/netbird/management/server/activity/store"
	nbpeer "github.com/netbirdio/netbird/management/server/peer"
	"github.com/netbirdio/netbird/management/server/selfhosted/flowconfig"
	"github.com/netbirdio/netbird/management/server/store"
	"github.com/netbirdio/netbird/management/server/types"
)

type testPeers struct {
	store.Store
	peer *nbpeer.Peer
}

func (p testPeers) GetPeerByPeerPubKey(_ context.Context, _ store.LockingStrength, key string) (*nbpeer.Peer, error) {
	if key == p.peer.Key {
		return p.peer, nil
	}
	return nil, fmt.Errorf("unknown key")
}
func (p testPeers) GetPeerGroupIDs(context.Context, store.LockingStrength, string, string) ([]string, error) {
	return []string{"ops"}, nil
}
func (p testPeers) GetPeerByIP(_ context.Context, _ store.LockingStrength, account string, ip net.IP) (*nbpeer.Peer, error) {
	if account == p.peer.AccountID && ip.String() == p.peer.IP.String() {
		return p.peer, nil
	}
	return nil, fmt.Errorf("unknown address")
}

func TestWireToQueryAndWebhook(t *testing.T) {
	var attempts atomic.Int32
	webhook := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Idempotency-Key") == "" {
			t.Error("missing idempotency key")
		}
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer webhook.Close()
	t.Setenv(webhookURL, webhook.URL)
	t.Setenv(webhookAccount, "organization")
	t.Setenv(flowconfig.SigningKeyEnv, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv(flowconfig.PublicURL, "https://vpn.test")
	require.NoError(t, flowconfig.Validate())
	s, err := Open(t.TempDir())
	require.NoError(t, err)
	defer s.Close()
	s.client = webhook.Client()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cfg := &types.ExtraSettings{FlowEnabled: true, FlowPacketCounterEnabled: true, FlowGroups: []string{"ops"}}
	changed, err := s.UpdateExtraSettings(ctx, "organization", "owner", cfg)
	require.NoError(t, err)
	require.True(t, changed)
	changed, err = s.UpdateExtraSettings(ctx, "organization", "owner", cfg)
	require.NoError(t, err)
	require.False(t, changed)
	_, err = s.db.Exec("UPDATE preferences SET streaming=1 WHERE account='organization'")
	require.NoError(t, err)

	key := make([]byte, 32)
	peer := &nbpeer.Peer{ID: "reporter", AccountID: "organization", Key: base64.StdEncoding.EncodeToString(key), Name: "office-mac", IP: netip.MustParseAddr("100.64.0.3"), Status: &nbpeer.PeerStatus{}}
	server := grpc.NewServer()
	flow.RegisterFlowServiceServer(server, &Receiver{Flows: s, Directory: LocalDirectory{Flows: s, Peers: testPeers{peer: peer}}})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	serverDone := make(chan error, 1)
	go func() { serverDone <- server.Serve(listener) }()
	defer func() {
		server.Stop()
		require.NoError(t, <-serverDone)
	}()
	conn, err := grpc.NewClient(listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer conn.Close()
	client := flow.NewFlowServiceClient(conn)
	credential := flowconfig.Desired(peer.ID, []string{"ops"}, cfg)
	require.True(t, credential.Enabled)
	require.False(t, flowconfig.Desired(peer.ID, []string{"visitors"}, cfg).Enabled)
	openStream := func(payload string) flow.FlowService_EventsClient {
		auth := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+credential.TokenSignature+"."+payload)
		stream, err := client.Events(auth)
		require.NoError(t, err)
		require.NoError(t, stream.Send(&flow.FlowEvent{IsInitiator: true}))
		return stream
	}
	stream := openStream(peer.ID)
	ack, err := stream.Recv()
	require.NoError(t, err)
	require.True(t, ack.IsInitiator)
	id := uuid.New()
	event := &flow.FlowEvent{PublicKey: key, EventId: id[:], Timestamp: timestamppb.Now(), FlowFields: &flow.FlowFields{
		FlowId: id[:], Direction: flow.Direction_EGRESS, Protocol: 6, SourceIp: peer.IP.AsSlice(), DestIp: []byte{10, 1, 0, 2},
		ConnectionInfo: &flow.FlowFields_PortInfo{PortInfo: &flow.PortInfo{DestPort: 443}}, NumOfStarts: 1, TxBytes: 42,
	}}
	for i := 0; i < 2; i++ {
		require.NoError(t, stream.Send(event))
		ack, err = stream.Recv()
		require.NoError(t, err)
		require.Equal(t, event.EventId, ack.EventId)
	}
	check := func(account, query string, total int) {
		w := httptest.NewRecorder()
		s.list(w, httptest.NewRequest("GET", "/events/network-traffic?"+query, nil), account)
		require.Equal(t, 200, w.Code, w.Body.String())
		var page struct {
			Total int              `json:"total_records"`
			Data  []map[string]any `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &page))
		require.Equal(t, total, page.Total)
		if total > 0 {
			require.Equal(t, float64(42), page.Data[0]["tx_bytes"])
		}
	}
	check("organization", "source_id=reporter&search=443&direction=EGRESS&page_size=1", 1)
	check("organization", "search=office-mac", 1)
	check("organization", "direction=INGRESS", 0)
	check("organization", "protocol=6&outcome=TYPE_START", 1)
	check("organization", "outcome=TYPE_DROP", 0)
	check("organization", "end_date=2000-01-01T00:00:00Z", 0)
	check("different-account", "", 0)
	_, err = s.sendNext(ctx)
	require.Error(t, err)
	sent, err := s.sendNext(ctx)
	require.NoError(t, err)
	require.True(t, sent)
	sent, err = s.sendNext(ctx)
	require.NoError(t, err)
	require.False(t, sent)
	require.EqualValues(t, 2, attempts.Load())
	_, err = openStream("different-peer").Recv()
	require.Equal(t, codes.Unauthenticated, status.Code(err))
	cfg.FlowGroups = []string{"other"}
	_, err = s.UpdateExtraSettings(ctx, "organization", "owner", cfg)
	require.NoError(t, err)
	require.NoError(t, stream.Send(event))
	_, err = stream.Recv()
	require.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestAuditWebhook(t *testing.T) {
	ctx := t.Context()
	got := make(chan string, 3)
	sink := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-NetBird-Event-Type") != "audit" {
			t.Error("incorrect event type header")
		}
		got <- r.Header.Get("Idempotency-Key")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer sink.Close()
	t.Setenv(webhookURL, sink.URL)
	t.Setenv(webhookAccount, "org-a")
	dir := t.TempDir()
	s, err := Open(dir)
	require.NoError(t, err)
	defer s.Close()
	s.client = sink.Client()
	audit, err := auditstore.NewSqlStore(ctx, dir, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	defer audit.Close(ctx)
	directory, listener, err := ServeDirectory(dir, LocalDirectory{}, audit)
	require.NoError(t, err)
	directoryDone := make(chan error, 1)
	go func() { directoryDone <- directory.Serve(listener) }()
	defer func() {
		require.NoError(t, directory.Close())
		require.ErrorIs(t, <-directoryDone, http.ErrServerClosed)
	}()
	delivery := &auditDelivery{store: s, directory: NewRemoteDirectory(dir)}
	now := time.Now().UTC()
	_, err = s.db.Exec("INSERT INTO preferences(account,streaming,stream_since) VALUES(?,1,?)", "org-a", now.Add(-time.Minute).UnixMilli())
	require.NoError(t, err)
	for _, event := range []*activity.Event{
		{AccountID: "org-a", Timestamp: now.Add(-time.Hour), Activity: activity.PeerApproved},
		{AccountID: "org-b", Timestamp: now, Activity: activity.PeerApproved},
		{AccountID: "org-a", Timestamp: now, Activity: activity.PeerApproved},
	} {
		_, err = audit.Save(ctx, event)
		require.NoError(t, err)
	}
	sent, err := s.sendAudit(ctx, delivery)
	require.NoError(t, err)
	require.True(t, sent)
	sent, err = s.sendAudit(ctx, delivery)
	require.NoError(t, err)
	require.False(t, sent)
	require.Len(t, got, 1)
	require.Contains(t, <-got, "audit/org-a/")
}
