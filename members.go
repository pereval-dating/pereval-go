package pereval

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// MembersService synchronizes profiles and manages their lifecycle.
type MembersService struct{ client *Client }

// Consent records when and how a member opted into network features.
type Consent struct {
	Network       bool      `json:"network"`
	CrossLanguage bool      `json:"cross_language"`
	World         bool      `json:"world"`
	GivenAt       time.Time `json:"given_at"`
	TextVersion   string    `json:"text_version,omitempty"`
}

// MarshalJSON avoids sending a zero timestamp when the network should record the date.
func (c Consent) MarshalJSON() ([]byte, error) {
	type fields Consent
	var given *time.Time
	if !c.GivenAt.IsZero() {
		given = &c.GivenAt
	}
	return json.Marshal(struct {
		fields
		GivenAt *time.Time `json:"given_at,omitempty"`
	}{fields(c), given})
}

// City keeps the profile city separate from the optional current coordinates.
type City struct {
	Name    string   `json:"name"`
	Country string   `json:"country"`
	Lat     *float64 `json:"lat,omitempty"`
	Lon     *float64 `json:"lon,omitempty"`
}

// Member is the profile submitted by the member's own platform.
type Member struct {
	// PreferredGenders replaces the complete list when sent with UpdatedAt.
	PreferredGenders  []string   `json:"preferred_genders,omitempty"`
	Recreate          bool       `json:"recreate,omitempty"`
	DeletionID        string     `json:"deletion_id,omitempty"`
	Videos            []Video    `json:"videos,omitempty"`
	Consent           Consent    `json:"consent"`
	DisplayName       string     `json:"display_name"`
	BirthYear         int        `json:"birth_year,omitempty"`
	BirthDate         string     `json:"birth_date,omitempty"`
	ShareReadReceipts *bool      `json:"share_read_receipts,omitempty"`
	UpdatedAt         *time.Time `json:"updated_at,omitempty"`
	Gender            string     `json:"gender"`
	AgeMin            int        `json:"age_min,omitempty"`
	AgeMax            int        `json:"age_max,omitempty"`
	Languages         []string   `json:"languages"`
	City              City       `json:"city"`
	Bio               string     `json:"bio"`
	Photos            []string   `json:"photos"`
	PhotoVerified     bool       `json:"photo_verified"`
	Intents           []string   `json:"intents"`
	ArrangementRole   string     `json:"-"` // Deprecated: ignored by the network.
	LastActiveAt      *time.Time `json:"last_active_at,omitempty"`
	HeightCM          *int       `json:"height_cm,omitempty"`
	ShowDistance      bool       `json:"show_distance,omitempty"`

	Verification *Verification `json:"verification,omitempty"`
}

// Verification identifies a partner verification method or a completed Pereval photo check.
type Verification struct {
	Method     string     `json:"method,omitempty"`
	Provider   string     `json:"provider,omitempty"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	CheckID    string     `json:"check_id,omitempty"`
}

// Deactivate temporarily hides the member and freezes their matches.
func (s MembersService) Deactivate(ctx context.Context, externalID string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/members/"+url.PathEscape(externalID)+"/deactivate", nil, nil)
}

// Restore reactivates a previously deactivated account.
func (s MembersService) Restore(ctx context.Context, externalID string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/members/"+url.PathEscape(externalID)+"/restore", nil, nil)
}

// Reinstate restores a member after a moderation decision.
func (s MembersService) Reinstate(ctx context.Context, externalID string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/members/"+url.PathEscape(externalID)+"/reinstate", nil, nil)
}

// Remove removes the member. Use account_deleted or left_network as the reason. An absent member
// counts as success.
func (s MembersService) Remove(ctx context.Context, externalID, reason string) error {
	c := s.client
	err := c.do(ctx, http.MethodDelete, "/v2/members/"+url.PathEscape(externalID)+"?reason="+url.QueryEscape(reason), nil, nil)
	if e, ok := err.(*Error); ok && e.Status == http.StatusNotFound {
		return nil
	}

	return err
}

// Touch records recent activity for one member.
func (s MembersService) Touch(ctx context.Context, externalID string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/members/"+url.PathEscape(externalID)+"/active", nil, nil)
}

// MemberResult reports the assigned network ID and photo verification status.
type MemberResult struct {
	ResumeRequired bool `json:"resume_required,omitempty"`

	Ignored       bool   `json:"ignored,omitempty"`
	NetworkID     string `json:"network_id"`
	PhotoVerified *bool  `json:"photo_verified,omitempty"`
	Verification  string `json:"verification,omitempty"`
}

// BatchMember pairs a local external ID with its profile.
type BatchMember struct {
	LocalID    string `json:"local_id,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
	Member
}

// BatchError describes a single failed item in a successful batch response.
type BatchError struct {
	Field      string `json:"field,omitempty"`
	Reason     string `json:"reason,omitempty"`
	DeletionID string `json:"deletion_id,omitempty"`

	Code    string `json:"code"`
	Message string `json:"message"`
}

// BatchResult contains either a member result or a per-item error.
type BatchResult struct {
	LocalID    string `json:"local_id,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
	MemberResult
	Error *BatchError `json:"error,omitempty"`
}

// Upsert creates or updates a profile by its ID on the calling platform.
func (s MembersService) Upsert(ctx context.Context, externalID string, m *Member) (MemberResult, error) {
	c := s.client
	var out MemberResult
	if m != nil && m.PreferredGenders != nil && len(m.PreferredGenders) == 0 {
		return out, errors.New("pereval: preferred_genders cannot be empty")
	}
	err := c.do(ctx, http.MethodPut, "/v2/members/"+url.PathEscape(externalID), m, &out)
	return out, err
}

// UpsertBatch submits multiple profiles. Inspect each result for an item-specific error.
func (s MembersService) UpsertBatch(ctx context.Context, members []BatchMember) ([]BatchResult, error) {
	c := s.client
	for _, m := range members {
		if m.PreferredGenders != nil && len(m.PreferredGenders) == 0 {
			return nil, errors.New("pereval: preferred_genders cannot be empty")
		}
	}
	return items[BatchResult](ctx, c, http.MethodPut, "/v2/members", map[string][]BatchMember{"items": members})
}

// TouchBatch records activity and returns the number of updated members.
func (s MembersService) TouchBatch(ctx context.Context, ids []string) (int, error) {
	c := s.client
	var out struct {
		Updated int `json:"updated"`
	}
	err := c.do(ctx, http.MethodPost, "/v2/activity", map[string][]string{"local_ids": ids}, &out)
	return out.Updated, err
}

// Patch calls PATCH /v2/members/{local_id}.
func (s MembersService) Patch(ctx context.Context, localID string, changes map[string]any) (MemberResult, error) {
	path := "/v2/members/" + url.PathEscape(localID)
	var out MemberResult
	err := s.client.do(ctx, http.MethodPatch, path, changes, &out)
	return out, err
}
