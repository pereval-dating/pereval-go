package pereval

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// MessagesService sends, reads and acknowledges messages.
type MessagesService struct{ client *Client }

// Message includes the text as shown to the viewer and any available original.
type Message struct {
	MessageID string `json:"message_id,omitempty"`
	MatchID   string `json:"match_id,omitempty"`
	Outgoing  bool   `json:"outgoing,omitempty"`

	HasPhoto        bool       `json:"has_photo,omitempty"`
	VoiceDurationMS int        `json:"voice_duration_ms,omitempty"`
	VideoDurationMS int        `json:"video_duration_ms,omitempty"`
	ReplyTo         string     `json:"reply_to,omitempty"`
	Liked           bool       `json:"liked,omitempty"`
	LikeVersion     int64      `json:"like_version,omitempty"`
	ReadAt          *time.Time `json:"read_at,omitempty"`
	Flags           []string   `json:"flags,omitempty"`
	Suspicious      bool       `json:"suspicious,omitempty"`
	From            string     `json:"from,omitempty"`
	ClientMessageID string     `json:"client_message_id,omitempty"`
	ID              string     `json:"id"`
	Text            string     `json:"text"`
	TextOriginal    string     `json:"text_original"`
	Translated      bool       `json:"translated"`
	Lang            string     `json:"lang"`
	CreatedAt       time.Time  `json:"created_at"`
}

// SendRequest identifies a message. Keep ClientMessageID stable across retries.
type SendRequest struct {
	ReplyTo         string `json:"reply_to,omitempty"`
	MatchID         string `json:"-"`
	LocalID         string `json:"local_id,omitempty"`
	From            string `json:"from,omitempty"`
	Text            string `json:"text"`
	ClientMessageID string `json:"client_message_id,omitempty"`
}

// Send posts a message to the specified match.
func (s MessagesService) Send(ctx context.Context, req SendRequest) (*Message, error) {
	var out Message
	err := s.client.do(ctx, http.MethodPost, "/v2/matches/"+url.PathEscape(req.MatchID)+"/messages", req, &out)
	return &out, err
}

// MarkRead acknowledges messages through the specified network message ID.
func (s MessagesService) MarkRead(ctx context.Context, matchID, as, upTo string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/matches/"+url.PathEscape(matchID)+"/read", map[string]string{"as": as, "up_to": upTo}, nil)
}

// List returns history for the viewer. Leave before empty to read the newest page.
func (s MessagesService) List(ctx context.Context, matchID, as, before string, limit int) ([]Message, error) {
	c := s.client
	q := url.Values{"as": {as}}
	if before != "" {
		q.Set("before", before)
	}
	if limit != 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	return items[Message](ctx, c, http.MethodGet, "/v2/matches/"+url.PathEscape(matchID)+"/messages?"+q.Encode(), nil)
}

// Remove calls DELETE /v2/matches/{match_id}/messages/{message_id}.
func (s MessagesService) Remove(ctx context.Context, matchID string, messageID string, localID string) error {
	q := url.Values{}
	q.Set("local_id", localID)
	path := "/v2/matches/" + url.PathEscape(matchID) + "/messages/" + url.PathEscape(messageID)
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return s.client.do(ctx, http.MethodDelete, path, nil, nil)
}

// MarkReadWithSharing calls POST /v2/matches/{match_id}/read.
func (s MessagesService) MarkReadWithSharing(ctx context.Context, matchID string, localID string, upTo string, share bool) error {
	path := "/v2/matches/" + url.PathEscape(matchID) + "/read"
	return s.client.do(ctx, http.MethodPost, path, map[string]any{"local_id": localID, "up_to": upTo, "share": share}, nil)
}
