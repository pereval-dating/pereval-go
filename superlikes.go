package pereval

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// SuperlikeResolution is final. Matched is present only for "applied".
type SuperlikeResolution struct {
	Status  string `json:"status"`
	Matched *bool  `json:"matched,omitempty"`
	MatchID string `json:"match_id,omitempty"`
}

// SendSuperlike requires Super, a stable ActionRef and the server-side CommerceKey.
// If the outcome is uncertain, resolve the same reference. Never fall back to Likes.Create.
func (s CommerceService) SendSuperlike(ctx context.Context, req LikeRequest) (*LikeResult, error) {
	if !req.Super {
		return nil, errors.New("pereval: commerce superlikes require Super")
	}
	reply, err := s.superlike(ctx, req.ActionRef, req, false)
	if err != nil {
		return nil, err
	}
	return &LikeResult{Matched: *reply.Matched, MatchID: reply.MatchID}, nil
}

// ResolveSuperlike settles an uncertain paid send. An absent receipt is
// permanently cancelled. Only a confirmed cancellation allows a refund.
func (s CommerceService) ResolveSuperlike(ctx context.Context, actionRef string) (*SuperlikeResolution, error) {
	return s.superlike(ctx, actionRef, struct{}{}, true)
}

func (s CommerceService) superlike(ctx context.Context, ref string, body any, resolve bool) (*SuperlikeResolution, error) {
	if ref == "" || strings.TrimSpace(ref) != ref || len(ref) > 128 {
		return nil, errors.New("pereval: invalid superlike action reference")
	}
	if strings.TrimSpace(s.client.CommerceKey) == "" {
		return nil, errors.New("pereval: missing commerce key")
	}
	path := "/v2/commerce/superlikes"
	if resolve {
		path += "/resolve"
	}
	var raw map[string]json.RawMessage
	if err := s.client.request(ctx, http.MethodPost, path, body, &raw, true, http.Header{"X-Action-Ref": {ref}}); err != nil {
		return nil, err
	}
	invalid := errors.New("pereval: invalid superlike receipt")
	var result SuperlikeResolution
	if resolve {
		if err := json.Unmarshal(raw["status"], &result.Status); err != nil {
			return nil, invalid
		}
		if result.Status == "cancelled" && raw["matched"] == nil && raw["match_id"] == nil {
			return &result, nil
		}
		if result.Status != "applied" {
			return nil, invalid
		}
	} else if raw["status"] != nil {
		return nil, invalid
	}
	if err := json.Unmarshal(raw["matched"], &result.Matched); err != nil || result.Matched == nil || *result.Matched != (raw["match_id"] != nil) {
		return nil, invalid
	}
	if *result.Matched {
		if err := json.Unmarshal(raw["match_id"], &result.MatchID); err != nil {
			return nil, invalid
		}
		id, err := uuid.Parse(result.MatchID)
		if err != nil || len(result.MatchID) != 36 || id == uuid.Nil {
			return nil, invalid
		}
	}
	return &result, nil
}
