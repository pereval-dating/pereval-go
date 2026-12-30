package pereval

import (
	"context"
	"fmt"
	"net/http"
)

// CapabilitiesService discovers the protocol and features available to a partner.
type CapabilitiesService struct{ client *Client }

// Capabilities describes the protocol, key mode and features available to this partner.
type Capabilities struct {
	WorldCountries     bool `json:"world_countries"`
	AudienceGeography  bool `json:"audience_geography"`
	PairActions        bool `json:"pair_actions"`
	CommerceSuperlikes bool `json:"commerce_superlikes"`

	GenderPreferences bool `json:"gender_preferences"`
	PartnerExchange   bool `json:"partner_exchange"`
	ProfileAttributes bool `json:"profile_attributes"`
	AttributeMappings bool `json:"attribute_mappings"`
	AttributeSearch   bool `json:"attribute_search"`
	AttributeAudience bool `json:"attribute_audience"`
	PhotoProof        bool `json:"photo_proof"`

	ChatPhotos           bool   `json:"chat_photos"`
	ChatVoice            bool   `json:"chat_voice"`
	ChatVideoNotes       bool   `json:"chat_video_notes"`
	Mode                 string `json:"mode"`
	CommerceEnabled      bool   `json:"commerce_enabled"`
	CommerceLiveZeroOnly bool   `json:"commerce_live_zero_only"`
	CommercePilot        bool   `json:"commerce_pilot"`
	ProtocolVersion      string `json:"protocol_version"`
	ClientMessageID      bool   `json:"client_message_id"`
	Videos               bool   `json:"videos"`
	PhotoChecks          bool   `json:"photo_checks"`
	ProfileModeration    bool   `json:"profile_moderation"`
}

// Get rejects missing or unknown modes so callers cannot mistake live data for a sandbox.
func (s CapabilitiesService) Get(ctx context.Context) (*Capabilities, error) {
	c := s.client
	var out Capabilities
	if err := c.do(ctx, http.MethodGet, "/v2/capabilities", nil, &out); err != nil {
		return nil, err
	}
	if out.Mode != "sandbox" && out.Mode != "live" {
		return nil, fmt.Errorf("pereval: unknown API mode %q", out.Mode)
	}
	return &out, nil
}
