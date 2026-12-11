package validator

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/netbirdio/netbird/management/server/peer"
	"github.com/netbirdio/netbird/management/server/types"
	"github.com/netbirdio/netbird/shared/management/networkmap/nmdata"
)

func TestManualApproval(t *testing.T) {
	ctx := t.Context()
	v := new(IntegratedValidatorImpl)
	extra := &types.ExtraSettings{PeerApprovalEnabled: true}
	existing := &peer.Peer{ID: "existing", Status: &peer.PeerStatus{Connected: true}}
	for _, user := range []string{"sso-user", ""} {
		newPeer := v.PreparePeer(ctx, "a", &peer.Peer{ID: "new", UserID: user}, nil, extra, false)
		blocked, _, err := v.IsNotValidPeer(ctx, "a", newPeer, nil, extra)
		require.NoError(t, err)
		require.True(t, blocked)
		valid, err := v.GetValidatedPeers(ctx, "a", nil, []*nmdata.Peer{types.TwinPeer(existing), types.TwinPeer(newPeer)}, extra)
		require.NoError(t, err)
		require.Contains(t, valid, existing.ID)
		require.NotContains(t, valid, newPeer.ID)
		newPeer.Status.Connected = true
		_, changed, err := v.ValidatePeer(ctx, &peer.Peer{Status: &peer.PeerStatus{}}, newPeer, "owner", "a", "", nil, extra)
		require.NoError(t, err)
		require.True(t, changed)
		require.True(t, newPeer.Status.Connected)
		require.False(t, newPeer.Status.RequiresApproval)
	}
}
