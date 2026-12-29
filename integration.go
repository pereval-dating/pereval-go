package pereval

import (
	"context"
	"net/http"
)

// IntegrationService reads and updates the platform's declared capabilities.
type IntegrationService struct{ client *Client }

// Integration is the platform's declaration for its current environment.
type Integration struct {
	Likes      *ReactionSetting `json:"likes,omitempty"`
	Superlikes *ReactionSetting `json:"superlikes,omitempty"`

	ProtocolVersion *string         `json:"integration_protocol_version"`
	Capabilities    map[string]bool `json:"capabilities"`
}

// IntegrationUpdate changes only supplied fields. Use a nil pointer stored in
// ProtocolVersion to send JSON null and clear a previously declared version.
type IntegrationUpdate struct {
	Likes      *ReactionSetting `json:"likes,omitempty"`
	Superlikes *ReactionSetting `json:"superlikes,omitempty"`

	ProtocolVersion **string        `json:"integration_protocol_version,omitempty"`
	Capabilities    map[string]bool `json:"capabilities,omitempty"`
}

// Get returns the stored integration settings.
func (s IntegrationService) Get(ctx context.Context) (*Integration, error) {
	var out Integration
	err := s.client.do(ctx, http.MethodGet, "/v2/integration", nil, &out)
	return &out, err
}

// Update changes the supplied settings and returns the resulting declaration.
func (s IntegrationService) Update(ctx context.Context, req IntegrationUpdate) (*Integration, error) {
	var out Integration
	err := s.client.do(ctx, http.MethodPatch, "/v2/integration", req, &out)
	return &out, err
}
