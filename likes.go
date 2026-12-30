package pereval

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// LikesService manages reactions and incoming likes.
type LikesService struct{ client *Client }

// SuperLike includes the sender's message and any available translation.
type SuperLike struct {
	Lang            string   `json:"lang,omitempty"`
	Message         string   `json:"message,omitempty"`
	MessageOriginal string   `json:"message_original,omitempty"`
	Translated      bool     `json:"translated"`
	Flags           []string `json:"flags,omitempty"`
}

// LikeResult reports whether a like created a match.
type LikeResult struct {
	Matched bool   `json:"matched"`
	MatchID string `json:"match_id"`
}

// LikeRequest sends a like or, with Super set, a superlike with an optional message.
// Reuse ActionRef only for retries of the same action.
type LikeRequest struct {
	RequireMessageVisibility string `json:"require_message_visibility,omitempty"`

	LocalID   string `json:"local_id,omitempty"`
	NetworkID string `json:"network_id,omitempty"`

	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
	Super     bool   `json:"super,omitempty"`
	Message   string `json:"message,omitempty"`
	ActionRef string `json:"-"`
}

// Create records a like and reports whether a new match was made.
func (s LikesService) Create(ctx context.Context, req LikeRequest) (*LikeResult, error) {
	if !req.Super && req.Message != "" {
		return nil, errors.New("pereval: a like message requires Super")
	}
	var out LikeResult
	err := s.client.action(ctx, http.MethodPost, "/v2/likes", req, &out, req.ActionRef)
	return &out, err
}

// Withdraw retracts a pending like. A completed match cannot be withdrawn this way.
func (s LikesService) Withdraw(ctx context.Context, from, to string, actionRef string) error {
	c := s.client
	return c.action(ctx, http.MethodDelete, "/v2/likes/"+url.PathEscape(to)+"?from="+url.QueryEscape(from), nil, nil, actionRef)
}

// UndoDislike returns a skipped profile to the feed.
func (s LikesService) UndoDislike(ctx context.Context, from, to string, actionRef string) error {
	c := s.client
	return c.action(ctx, http.MethodDelete, "/v2/dislikes/"+url.PathEscape(to)+"?from="+url.QueryEscape(from), nil, nil, actionRef)
}

func (c *Client) action(ctx context.Context, method, path string, body, out any, ref string) error {
	if ref == "" {
		return c.do(ctx, method, path, body, out)
	}
	return c.request(ctx, method, path, body, out, false, http.Header{"X-Action-Ref": {ref}})
}

// Dislike skips a profile for the current member.
func (s LikesService) Dislike(ctx context.Context, from, to string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/dislikes", map[string]string{"from": from, "to": to}, nil)
}

// Pair identifies a local sender and a remote network profile.
type Pair struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// IncomingLike describes a pending like received by a local member.
type IncomingLike struct {
	Super bool `json:"super,omitempty"`

	From    Profile   `json:"from"`
	LikedAt time.Time `json:"liked_at"`
}

// DislikeBatch submits multiple skips in a single request.
func (s LikesService) DislikeBatch(ctx context.Context, pairs []Pair) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/dislikes", map[string][]Pair{"items": pairs}, nil)
}

// List returns incoming likes awaiting a response.
func (s LikesService) List(ctx context.Context, member string, limit int) ([]IncomingLike, error) {
	c := s.client
	path := "/v2/members/" + url.PathEscape(member) + "/likes"
	if limit != 0 {
		path += "?limit=" + strconv.Itoa(limit)
	}
	return items[IncomingLike](ctx, c, http.MethodGet, path, nil, profileCardHeaders(ctx))
}

// IncomingLikesPage contains current profiles and permissions for the recipient.
type IncomingLikesPage struct {
	Items      []IncomingLike `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
	Total      int            `json:"total"`
}

// IncomingPage fetches current incoming likes. Use an empty cursor for the
// first page and stop when NextCursor is empty. Limit zero uses the API default.
func (s LikesService) IncomingPage(ctx context.Context, localID string, limit int, cursor string) (*IncomingLikesPage, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	query := url.Values{"direction": {"incoming"}}
	if limit != 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/likes?" + query.Encode()
	var page IncomingLikesPage
	if err := s.client.request(ctx, http.MethodGet, path, nil, &page, false, profileCardHeaders(ctx)); err != nil {
		return nil, err
	}
	if page.Items == nil {
		return nil, errors.New("pereval: missing incoming likes")
	}
	return &page, nil
}
