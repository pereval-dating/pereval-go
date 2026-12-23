package pereval

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ModerationService handles blocks and reports.
type ModerationService struct{ client *Client }

// BlockRequest controls whether blocking also erases both users' history.
type BlockRequest struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Erase bool   `json:"erase"`
}

// Block prevents future contact between two members.
func (s ModerationService) Block(ctx context.Context, req BlockRequest) error {
	return s.client.do(ctx, http.MethodPost, "/v2/blocks", req, nil)
}

// Report submits a member complaint to the network.
func (s ModerationService) Report(ctx context.Context, from, to, reason, comment string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v2/reports", map[string]string{"from": from, "to": to, "reason": reason, "comment": comment}, nil)
}

// Blocks calls GET /v2/members/{local_id}/blocks.
func (s ModerationService) Blocks(ctx context.Context, localID string, after string) (map[string]any, error) {
	q := url.Values{}
	if after != "" {
		q.Set("after", after)
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/blocks"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out map[string]any
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// Unblock calls DELETE /v2/members/{local_id}/blocks/{block_id}.
func (s ModerationService) Unblock(ctx context.Context, localID string, blockID string) error {
	path := "/v2/members/" + url.PathEscape(localID) + "/blocks/" + url.PathEscape(blockID)
	return s.client.do(ctx, http.MethodDelete, path, nil, nil)
}

// Member calls GET /v2/moderation/member.
func (s ModerationService) Member(ctx context.Context, localID string) (map[string]any, error) {
	q := url.Values{}
	q.Set("local_id", localID)
	path := "/v2/moderation/member"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out map[string]any
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// MemberAction calls POST /v2/moderation/member.
func (s ModerationService) MemberAction(ctx context.Context, input map[string]any) error {
	path := "/v2/moderation/member"
	return s.client.do(ctx, http.MethodPost, path, input, nil)
}

// Cases calls GET /v2/moderation/cases.
func (s ModerationService) Cases(ctx context.Context, state string, offset int) (map[string]any, error) {
	q := url.Values{}
	if state != "" {
		q.Set("state", state)
	}
	if offset != 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	path := "/v2/moderation/cases"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out map[string]any
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// Evidence calls POST /v2/moderation/cases/{case_id}/evidence.
func (s ModerationService) Evidence(ctx context.Context, caseID string) (map[string]any, error) {
	path := "/v2/moderation/cases/" + url.PathEscape(caseID) + "/evidence"
	var out map[string]any
	err := s.client.do(ctx, http.MethodPost, path, nil, &out)
	return out, err
}

// Material calls POST /v2/moderation/cases/{case_id}/materials/{item_id}.
func (s ModerationService) Material(ctx context.Context, caseID string, itemID string) (map[string]any, error) {
	path := "/v2/moderation/cases/" + url.PathEscape(caseID) + "/materials/" + url.PathEscape(itemID)
	var out map[string]any
	err := s.client.do(ctx, http.MethodPost, path, nil, &out)
	return out, err
}

// Context calls POST /v2/moderation/cases/{case_id}/materials/{item_id}/context.
func (s ModerationService) Context(ctx context.Context, caseID string, itemID string, reason string) (map[string]any, error) {
	path := "/v2/moderation/cases/" + url.PathEscape(caseID) + "/materials/" + url.PathEscape(itemID) + "/context"
	var out map[string]any
	err := s.client.do(ctx, http.MethodPost, path, map[string]any{"reason": reason}, &out)
	return out, err
}

// Act calls POST /v2/moderation/actions.
func (s ModerationService) Act(ctx context.Context, input map[string]any) error {
	path := "/v2/moderation/actions"
	return s.client.do(ctx, http.MethodPost, path, input, nil)
}

// ReportItem calls POST /v2/reports.
func (s ModerationService) ReportItem(ctx context.Context, input map[string]any) error {
	path := "/v2/reports"
	return s.client.do(ctx, http.MethodPost, path, input, nil)
}
