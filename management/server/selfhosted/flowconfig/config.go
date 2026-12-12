// Package flowconfig configures the self-hosted flow receiver for stock clients.
package flowconfig

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"slices"
	"time"

	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/netbirdio/netbird/management/server/types"
	"github.com/netbirdio/netbird/shared/management/proto"
)

const (
	PublicURL     = "NB_SELFHOST_FLOW_URL"
	SigningKeyEnv = "NB_SELFHOST_FLOW_SECRET"
)

func Validate() error {
	addr, err := url.Parse(os.Getenv(PublicURL))
	if err != nil || addr.Scheme != "https" || addr.Hostname() == "" || addr.User != nil || (addr.Path != "" && addr.Path != "/") || addr.RawQuery != "" || addr.Fragment != "" {
		return fmt.Errorf("%s must be an HTTPS origin", PublicURL)
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv(SigningKeyEnv))
	if err != nil || len(key) < 32 {
		return fmt.Errorf("%s must contain at least 32 random bytes encoded in base64", SigningKeyEnv)
	}
	return nil
}

func Signature(peerID string) string {
	key, _ := base64.StdEncoding.DecodeString(os.Getenv(SigningKeyEnv)) // validated at startup
	h := hmac.New(sha256.New, key)
	h.Write([]byte("netbird-selfhost-flow/v1/" + peerID))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func Enabled(settings *types.ExtraSettings, groups []string) bool {
	if settings == nil || !settings.FlowEnabled {
		return false
	}
	if len(settings.FlowGroups) == 0 {
		return true
	}
	for _, id := range groups {
		if slices.Contains(settings.FlowGroups, id) {
			return true
		}
	}
	return false
}

// Apply only to a full configuration or credential refresh. A fabricated
// NetbirdConfig on a network-map-only update would overwrite relay settings.
func Apply(peerID string, groups []string, config *proto.NetbirdConfig, settings *types.ExtraSettings) {
	if config == nil {
		return
	}
	if desired := Desired(peerID, groups, settings); desired != nil {
		config.Flow = desired
	}
}

func Desired(peerID string, groups []string, settings *types.ExtraSettings) *proto.FlowConfig {
	if os.Getenv(PublicURL) == "" {
		return nil
	}
	flow := &proto.FlowConfig{Interval: durationpb.New(time.Minute)}
	if Enabled(settings, groups) {
		flow.Enabled = true
		flow.Counters = settings.FlowPacketCounterEnabled
		flow.Url = os.Getenv(PublicURL)
		flow.TokenPayload = peerID
		flow.TokenSignature = Signature(peerID)
	}
	return flow
}
