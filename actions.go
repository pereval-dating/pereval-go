package pereval

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// ReactionSetting controls receiving (Enabled) and sending (SendEnabled).
// MessageVisibility applies only to Superlikes.
type ReactionSetting struct {
	Enabled           *bool  `json:"enabled,omitempty"`
	SendEnabled       *bool  `json:"send_enabled,omitempty"`
	MessageVisibility string `json:"message_visibility,omitempty"`
}

// ActionSettings is private to the issuing platform. An empty object clears
// member overrides when used with SetMember.
type ActionSettings struct {
	Likes      *ReactionSetting `json:"likes,omitempty"`
	Superlikes *ReactionSetting `json:"superlikes,omitempty"`
}

// MemberActions replaces a member's settings using both returned guards.
type MemberActions struct {
	NetworkID string         `json:"network_id"`
	Revision  int64          `json:"revision"`
	Actions   ActionSettings `json:"actions"`
}

// PairAction is a decision for this viewer and peer, independent of balance.
type PairAction struct {
	Enabled           bool   `json:"enabled"`
	MessageVisibility string `json:"message_visibility,omitempty"`
}

// PairActions reports effective permissions on a profile.
type PairActions struct {
	Like      PairAction `json:"like"`
	Superlike PairAction `json:"superlike"`
}

// ActionsService manages private, per-member overrides.
type ActionsService struct{ client *Client }

// GetMember reads the member's settings and revision.
func (s ActionsService) GetMember(ctx context.Context, localID string) (*MemberActions, error) {
	return s.member(ctx, localID, http.MethodGet, nil)
}

// SetMember replaces the settings. Refresh on a revision conflict.
func (s ActionsService) SetMember(ctx context.Context, localID string, input MemberActions) (*MemberActions, error) {
	return s.member(ctx, localID, http.MethodPut, input)
}

func (s ActionsService) member(ctx context.Context, localID, method string, body any) (*MemberActions, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	var out MemberActions
	err := s.client.do(ctx, method, "/v2/members/"+url.PathEscape(localID)+"/actions", body, &out)
	return &out, err
}
