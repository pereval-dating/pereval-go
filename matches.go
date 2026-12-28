package pereval

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// MatchesService lists matches and manages shared history.
type MatchesService struct{ client *Client }

// EndMatchRequest controls whether both sides lose history and when they can meet again.
type EndMatchRequest struct {
	MatchID, By  string
	Erase        bool
	CooldownDays int
}

// End closes a match. Set Erase explicitly to remove both users' history.
func (s MatchesService) End(ctx context.Context, req EndMatchRequest) error {
	q := url.Values{"by": {req.By}, "erase": {strconv.FormatBool(req.Erase)}, "cooldown_days": {strconv.Itoa(req.CooldownDays)}}
	return s.client.do(ctx, http.MethodDelete, "/v2/matches/"+url.PathEscape(req.MatchID)+"?"+q.Encode(), nil, nil)
}

// ClearHistory clears history for the specified participant only.
func (s MatchesService) ClearHistory(ctx context.Context, matchID, as string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/matches/"+url.PathEscape(matchID)+"/clear", map[string]string{"as": as}, nil)
}

// Match describes the other member and whether the conversation is frozen.
type Match struct {
	LastMessage *Message `json:"last_message,omitempty"`
	UnreadCount *int64   `json:"unread_count,omitempty"`

	MatchID      string    `json:"match_id"`
	With         Profile   `json:"with"`
	CreatedAt    time.Time `json:"created_at"`
	Frozen       bool      `json:"frozen"`
	FreezeReason string    `json:"freeze_reason,omitempty"`
}

// List returns open matches for a local external ID.
func (s MatchesService) List(ctx context.Context, member string) ([]Match, error) {
	c := s.client
	return items[Match](ctx, c, http.MethodGet, "/v2/members/"+url.PathEscape(member)+"/matches", nil)
}

// MatchCapabilities describes which attachments this participant can send.
type MatchCapabilities struct {
	CanSendText            bool `json:"can_send_text"`
	CanReply               bool `json:"can_reply"`
	CanLikeMessage         bool `json:"can_like_message"`
	CanReceiveReadReceipts bool `json:"can_receive_read_receipts"`
	CanSendPhoto           bool `json:"can_send_photo"`
	CanSendVoice           bool `json:"can_send_voice"`
	CanSendVideoNote       bool `json:"can_send_video_note"`
}

// Capabilities checks directional attachment support in this match.
func (s MatchesService) Capabilities(ctx context.Context, match, viewer string) (*MatchCapabilities, error) {
	var out MatchCapabilities
	path := "/v2/matches/" + url.PathEscape(match) + "/capabilities?" + url.Values{"as": {viewer}}.Encode()
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}
