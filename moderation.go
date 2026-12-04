package pereval

import (
	"context"
	"net/http"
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
	return s.client.do(ctx, http.MethodPost, "/v1/blocks", req, nil)
}

// Report submits a member complaint to the network.
func (s ModerationService) Report(ctx context.Context, from, to, reason, comment string) error {
	c := s.client
	return c.do(ctx, http.MethodPost, "/v1/reports", map[string]string{"from": from, "to": to, "reason": reason, "comment": comment}, nil)
}
