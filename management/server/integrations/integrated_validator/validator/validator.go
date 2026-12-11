package validator

import (
	"context"

	cachestore "github.com/eko/gocache/lib/v4/store"

	"github.com/netbirdio/netbird/management/internals/modules/peers"
	"github.com/netbirdio/netbird/management/server/activity"
	nbpeer "github.com/netbirdio/netbird/management/server/peer"
	"github.com/netbirdio/netbird/management/server/settings"
	"github.com/netbirdio/netbird/management/server/types"
	"github.com/netbirdio/netbird/shared/management/networkmap/nmdata"
	"github.com/netbirdio/netbird/shared/management/proto"
	"github.com/netbirdio/netbird/shared/management/status"
)

type IntegratedValidatorImpl struct{}

func NewIntegratedValidator(_ context.Context, _ peers.Manager, _ settings.Manager, _ activity.Store, _ cachestore.StoreInterface) (*IntegratedValidatorImpl, error) {
	return &IntegratedValidatorImpl{}, nil
}

func (v *IntegratedValidatorImpl) ValidateExtraSettings(context.Context, *types.ExtraSettings, *types.ExtraSettings, string, string) error {
	return nil
}

func (v *IntegratedValidatorImpl) ValidatePeer(_ context.Context, update *nbpeer.Peer, current *nbpeer.Peer, _ string, _ string, _ string, _ []string, extra *types.ExtraSettings) (*nbpeer.Peer, bool, error) {
	if update.Status == nil {
		return update, false, nil
	}
	if update.Status.RequiresApproval && (extra == nil || !extra.PeerApprovalEnabled) {
		return nil, false, status.Errorf(status.PreconditionFailed, "enable peer approval first")
	}
	if current.Status == nil {
		current.Status = &nbpeer.PeerStatus{}
	}
	changed := current.Status.RequiresApproval != update.Status.RequiresApproval
	current.Status.RequiresApproval = update.Status.RequiresApproval
	return update, changed, nil
}

func (v *IntegratedValidatorImpl) PreparePeer(_ context.Context, _ string, peer *nbpeer.Peer, _ []string, extra *types.ExtraSettings, _ bool) *nbpeer.Peer {
	p := peer.Copy()
	if p.Status == nil {
		p.Status = &nbpeer.PeerStatus{}
	}
	// Service-created proxy peers already authenticate through the proxy service.
	p.Status.RequiresApproval = extra != nil && extra.PeerApprovalEnabled && !p.ProxyMeta.Embedded
	return p
}

func (v *IntegratedValidatorImpl) IsNotValidPeer(_ context.Context, _ string, p *nbpeer.Peer, _ []string, extra *types.ExtraSettings) (bool, bool, error) {
	return extra != nil && extra.PeerApprovalEnabled && (p.Status == nil || p.Status.RequiresApproval), false, nil
}

func (v *IntegratedValidatorImpl) GetValidatedPeers(_ context.Context, _ string, _ []*nmdata.Group, peers []*nmdata.Peer, extra *types.ExtraSettings) (map[string]struct{}, error) {
	validatedPeers := make(map[string]struct{})
	for _, p := range peers {
		if p == nil || (extra != nil && extra.PeerApprovalEnabled && p.RequiresApproval) {
			continue
		}
		validatedPeers[p.ID] = struct{}{}
	}
	return validatedPeers, nil
}

func (v *IntegratedValidatorImpl) GetInvalidPeers(_ context.Context, _ string, _ *types.ExtraSettings) (map[string]string, error) {
	return make(map[string]string), nil
}

func (v *IntegratedValidatorImpl) PeerDeleted(_ context.Context, _, _ string, _ *types.ExtraSettings) error {
	return nil
}

func (v *IntegratedValidatorImpl) SetPeerInvalidationListener(_ func(accountID string, peerIDs []string)) {
}

func (v *IntegratedValidatorImpl) SetPeerValidationChangeListener(_ func(accountID string, peerIDs []string)) {
}

func (v *IntegratedValidatorImpl) Stop(_ context.Context) {
}

func (v *IntegratedValidatorImpl) ValidateFlowResponse(_ context.Context, _ string, flowResponse *proto.PKCEAuthorizationFlow) *proto.PKCEAuthorizationFlow {
	return flowResponse
}
