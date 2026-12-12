package traffic

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"strings"
	"time"

	"github.com/netbirdio/netbird/management/server/activity"
	"github.com/netbirdio/netbird/management/server/selfhosted/flowconfig"
	"github.com/netbirdio/netbird/management/server/store"
)

const (
	DataDirEnv    = "NB_SELFHOST_EVENTS_DIR"
	socketFile    = "management.sock"
	auditPageSize = 200
)

var (
	errDenied    = errors.New("reporter not authorized")
	errDirectory = errors.New("management directory unavailable")
)

type reportLookup struct {
	PeerID, PublicKey                  string
	Source, Destination                netip.AddrPort
	SourceResource, DestResource, Rule string
}

type reportDirectory struct {
	AccountID                    string
	Source, Destination          map[string]any
	UserID, PolicyID, PolicyName string
}

type Directory interface {
	Resolve(context.Context, reportLookup) (reportDirectory, error)
}

type LocalDirectory struct {
	Peers store.Store
	Flows *Store
}

func (d LocalDirectory) Resolve(ctx context.Context, q reportLookup) (reportDirectory, error) {
	peer, err := d.Peers.GetPeerByPeerPubKey(ctx, store.LockingStrengthNone, q.PublicKey)
	if err != nil || peer.ID != q.PeerID || peer.Status == nil || peer.Status.RequiresApproval || peer.Status.LoginExpired {
		return reportDirectory{}, errDenied
	}
	settings, err := d.Flows.GetExtraSettings(ctx, peer.AccountID)
	if err != nil {
		return reportDirectory{}, errDirectory
	}
	var groups []string
	if len(settings.FlowGroups) != 0 {
		groups, err = d.Peers.GetPeerGroupIDs(ctx, store.LockingStrengthNone, peer.AccountID, peer.ID)
		if err != nil {
			return reportDirectory{}, errDirectory
		}
	}
	if !flowconfig.Enabled(settings, groups) {
		return reportDirectory{}, errDenied
	}
	source, userID := d.endpoint(ctx, peer.AccountID, q.Source, q.SourceResource)
	destination, _ := d.endpoint(ctx, peer.AccountID, q.Destination, q.DestResource)
	result := reportDirectory{AccountID: peer.AccountID, Source: source, Destination: destination, UserID: userID, PolicyID: q.Rule}
	if q.Rule != "" {
		if p, err := d.Peers.GetPolicyByIDOrPublicID(ctx, store.LockingStrengthNone, peer.AccountID, q.Rule); err == nil {
			result.PolicyID, result.PolicyName = p.ID, p.Name
		}
	}
	return result, nil
}

func (d LocalDirectory) endpoint(ctx context.Context, account string, addr netip.AddrPort, resourceID string) (map[string]any, string) {
	endpoint := map[string]any{"id": "", "name": "", "dns_label": "", "os": "", "type": "UNKNOWN", "address": addr.String(), "geo_location": map[string]string{"city_name": "", "country_code": ""}}
	if resourceID != "" {
		endpoint["id"] = resourceID
		if res, err := d.Peers.GetNetworkResourceByIDOrPublicID(ctx, store.LockingStrengthNone, account, resourceID); err == nil {
			endpoint["id"], endpoint["name"], endpoint["type"] = res.ID, res.Name, strings.ToUpper(res.Type.String())+"_RESOURCE"
		} else if route, err := d.Peers.GetRouteByIDOrPublicID(ctx, store.LockingStrengthNone, account, resourceID); err == nil {
			endpoint["id"], endpoint["name"], endpoint["type"] = route.ID, route.NetID, "ROUTE"
		}
		return endpoint, ""
	}
	p, err := d.Peers.GetPeerByIP(ctx, store.LockingStrengthNone, account, net.IP(addr.Addr().AsSlice()))
	if err != nil {
		return endpoint, ""
	}
	endpoint["id"], endpoint["name"], endpoint["dns_label"], endpoint["os"], endpoint["type"] = p.ID, p.Name, p.DNSLabel, p.Meta.OS, "PEER"
	endpoint["geo_location"] = map[string]string{"city_name": p.Location.CityName, "country_code": p.Location.CountryCode}
	return endpoint, p.UserID
}

type auditLookup struct {
	Account string
	Offset  int
}

// ServeDirectory is reachable only through the restricted socket in the shared
// events volume. The management HTTP router never mounts these handlers.
func ServeDirectory(dir string, d LocalDirectory, audit activity.Store) (*http.Server, net.Listener, error) {
	listener, err := listenPrivate(filepath.Join(dir, socketFile))
	if err != nil {
		return nil, nil, err
	}
	router := http.NewServeMux()
	router.HandleFunc("POST /report", func(w http.ResponseWriter, r *http.Request) {
		var q reportLookup
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || !q.Source.IsValid() || !q.Destination.IsValid() {
			http.Error(w, "invalid report", http.StatusBadRequest)
			return
		}
		result, err := d.Resolve(r.Context(), q)
		if err != nil {
			if errors.Is(err, errDenied) {
				http.Error(w, "reporter not authorized", http.StatusForbidden)
			} else {
				http.Error(w, "directory unavailable", http.StatusServiceUnavailable)
			}
			return
		}
		_ = json.NewEncoder(w).Encode(result)
	})
	router.HandleFunc("POST /audit", func(w http.ResponseWriter, r *http.Request) {
		var q auditLookup
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&q) != nil || q.Account == "" || q.Offset < 0 {
			http.Error(w, "invalid audit query", http.StatusBadRequest)
			return
		}
		events, err := audit.Get(r.Context(), q.Account, q.Offset, auditPageSize, true)
		if err != nil {
			http.Error(w, "audit store unavailable", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(events)
	})
	return &http.Server{Handler: router, ReadHeaderTimeout: 5 * time.Second}, listener, nil
}
