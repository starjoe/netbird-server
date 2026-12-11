package traffic

import (
	"context"
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/xid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	flow "github.com/netbirdio/netbird/flow/proto"
	"github.com/netbirdio/netbird/management/server/selfhosted/flowconfig"
)

type Receiver struct {
	flow.UnimplementedFlowServiceServer
	Flows     *Store
	Directory Directory
}

// Events authenticates the reporter independently of the IPs it observed.
// Membership and collection preferences are rechecked on every write.
func (r *Receiver) Events(stream flow.FlowService_EventsServer) error {
	ctx := stream.Context()
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(values) != 1 || !strings.HasPrefix(values[0], "Bearer ") {
		return status.Error(codes.Unauthenticated, "missing flow credential")
	}
	signature, peerID, ok := strings.Cut(strings.TrimPrefix(values[0], "Bearer "), ".")
	if !ok || peerID == "" || !hmac.Equal([]byte(signature), []byte(flowconfig.Signature(peerID))) {
		return status.Error(codes.Unauthenticated, "invalid flow credential")
	}
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	if !first.IsInitiator {
		return status.Error(codes.InvalidArgument, "expected flow handshake")
	}
	if err := stream.SendHeader(metadata.Pairs("flow-version", "1")); err != nil {
		return err
	}
	if err := stream.Send(&flow.FlowEventAck{IsInitiator: true}); err != nil {
		return err
	}
	for {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err = r.receive(ctx, peerID, event); err != nil {
			return err
		}
		if err = stream.Send(&flow.FlowEventAck{EventId: event.EventId}); err != nil {
			return err
		}
	}
}

func (r *Receiver) receive(ctx context.Context, peerID string, event *flow.FlowEvent) error {
	if len(event.PublicKey) != 32 || len(event.EventId) != 16 || event.FlowFields == nil || len(event.FlowFields.FlowId) != 16 || event.Timestamp.CheckValid() != nil {
		return status.Error(codes.InvalidArgument, "invalid event")
	}
	f := event.FlowFields
	ports := f.GetPortInfo()
	src, srcOK := netip.AddrFromSlice(f.SourceIp)
	dst, dstOK := netip.AddrFromSlice(f.DestIp)
	if !srcOK || !dstOK || ports.GetSourcePort() > 65535 || ports.GetDestPort() > 65535 || f.Protocol > 255 || len(f.RuleId) > 128 || len(f.SourceResourceId) > 128 || len(f.DestResourceId) > 128 {
		return status.Error(codes.InvalidArgument, "invalid flow fields")
	}
	res, err := r.Directory.Resolve(ctx, reportLookup{
		PeerID: peerID, PublicKey: base64.StdEncoding.EncodeToString(event.PublicKey),
		Source:         netip.AddrPortFrom(src.Unmap(), uint16(ports.GetSourcePort())),
		Destination:    netip.AddrPortFrom(dst.Unmap(), uint16(ports.GetDestPort())),
		SourceResource: recordID(f.SourceResourceId), DestResource: recordID(f.DestResourceId), Rule: recordID(f.RuleId),
	})
	if errors.Is(err, errDenied) {
		return status.Error(codes.PermissionDenied, "reporter not authorized")
	}
	if err != nil {
		return status.Error(codes.Unavailable, "management directory unavailable")
	}
	start, end := event.Timestamp.AsTime(), event.Timestamp.AsTime()
	if event.WindowStart != nil && event.WindowStart.CheckValid() == nil && !event.WindowStart.AsTime().IsZero() {
		start = event.WindowStart.AsTime()
	}
	if event.WindowEnd != nil && event.WindowEnd.CheckValid() == nil && !event.WindowEnd.AsTime().IsZero() {
		end = event.WindowEnd.AsTime()
	}
	id, _ := uuid.FromBytes(event.EventId)
	flowID, _ := uuid.FromBytes(f.FlowId)
	eventType := f.Type
	if eventType == flow.Type_TYPE_UNKNOWN {
		switch {
		case f.NumOfDrops > 0:
			eventType = flow.Type_TYPE_DROP
		case f.NumOfStarts > 0:
			eventType = flow.Type_TYPE_START
		case f.NumOfEnds > 0:
			eventType = flow.Type_TYPE_END
		}
	}
	body := map[string]any{
		"id": id.String(), "flow_id": flowID.String(), "reporter_id": peerID,
		"source": res.Source, "destination": res.Destination, "user": map[string]string{"id": res.UserID, "email": "", "name": ""},
		"policy":   map[string]string{"id": res.PolicyID, "name": res.PolicyName},
		"protocol": f.Protocol, "direction": f.Direction.String(),
		"icmp":       map[string]uint32{"type": f.GetIcmpInfo().GetIcmpType(), "code": f.GetIcmpInfo().GetIcmpCode()},
		"rx_packets": f.RxPackets, "tx_packets": f.TxPackets, "rx_bytes": f.RxBytes, "tx_bytes": f.TxBytes,
		"num_of_starts": f.NumOfStarts, "num_of_ends": f.NumOfEnds, "num_of_drops": f.NumOfDrops,
		"window_start": start.UTC(), "window_end": end.UTC(),
		"events": []map[string]any{{"type": eventType.String(), "timestamp": event.Timestamp.AsTime().UTC()}},
	}
	data, err := json.Marshal(body)
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid flow record")
	}
	if err = r.Flows.save(ctx, res.AccountID, peerID, id.String(), end, data); err != nil {
		return status.Error(codes.Unavailable, "flow storage unavailable")
	}
	return nil
}

func recordID(raw []byte) string {
	if len(raw) == 12 {
		if id, err := xid.FromBytes(raw); err == nil {
			return id.String()
		}
	}
	return string(raw)
}
