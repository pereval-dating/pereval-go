package pereval

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// AttributesService provides partner attributes operations.
type AttributesService struct{ client *Client }

// AudienceService provides partner audience operations.
type AudienceService struct{ client *Client }

// ReactionsService provides partner reactions operations.
type ReactionsService struct{ client *Client }

// ExchangeService provides partner exchange operations.
type ExchangeService struct{ client *Client }

// Definitions — List voluntary versioned definitions for manual bindings.
func (s AttributesService) Definitions(ctx context.Context) (*AttributeDefinitions, error) {
	path := "/v2/integration/attribute-definitions"
	var out AttributeDefinitions
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// Catalogs — List partners with published fields or fetch a selected catalog.
func (s AttributesService) Catalogs(ctx context.Context, partnerID string) (*MappingCatalogs, error) {
	path := "/v2/integration/attribute-catalogs"
	if partnerID != "" {
		path += "?" + url.Values{"partner_id": {partnerID}}.Encode()
	}
	var out MappingCatalogs
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// GetCatalog — Read the authenticated platform's profile fields.
func (s AttributesService) GetCatalog(ctx context.Context) (*AttributeCatalog, error) {
	path := "/v2/integration/attributes"
	var out AttributeCatalog
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// SetCatalog — Replace the authenticated platform's profile fields.
func (s AttributesService) SetCatalog(ctx context.Context, input AttributeCatalog) (*AttributeCatalog, error) {
	path := "/v2/integration/attributes"
	var out AttributeCatalog
	err := s.client.do(ctx, http.MethodPut, path, input, &out)
	return &out, err
}

// GetMappings — Read your mapping settings and warnings.
func (s AttributesService) GetMappings(ctx context.Context) (*MappingSettings, error) {
	path := "/v2/integration/attribute-mappings"
	var out MappingSettings
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// SetMappings — Replace published fields, common bindings and private rules.
func (s AttributesService) SetMappings(ctx context.Context, input MappingConfig) (*MappingSettings, error) {
	path := "/v2/integration/attribute-mappings"
	var out MappingSettings
	err := s.client.do(ctx, http.MethodPut, path, input, &out)
	return &out, err
}

// Preview — Test one condition against an invented answer.
func (s AttributesService) Preview(ctx context.Context, input MappingPreview) (*MappingResult, error) {
	path := "/v2/integration/attribute-mappings/preview"
	var out MappingResult
	err := s.client.do(ctx, http.MethodPost, path, input, &out)
	return &out, err
}

// GetAnswers — Read your own member's approved display answers and revision.
func (s AttributesService) GetAnswers(ctx context.Context, localID string) (*AttributeAnswers, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/attributes"
	var out AttributeAnswers
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// SetAnswers — Replace only your own member's optional answers.
func (s AttributesService) SetAnswers(ctx context.Context, localID string, input AttributeAnswers) (*AttributeAnswers, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/attributes"
	var out AttributeAnswers
	err := s.client.do(ctx, http.MethodPut, path, input, &out)
	return &out, err
}

// Feed — Request a feed with localized profile fields and optional search conditions.
func (s AttributesService) Feed(ctx context.Context, localID string, input AttributeFeedRequest, requestRef string) (*AttributeFeedPage, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/attribute-feed"
	if input.Countries != nil && len(input.Countries) == 0 {
		return nil, errors.New("pereval: countries must not be empty")
	}
	var out AttributeFeedPage
	headers := profileCardHeaders(ctx)
	if requestRef != "" {
		headers.Set("X-Feed-Request-Ref", requestRef)
	}
	err := s.client.request(ctx, http.MethodPost, path, input, &out, false, headers)
	return &out, err
}

// GetPartner — Read your platform's mandatory audience rules.
func (s AudienceService) GetPartner(ctx context.Context) (*Audience, error) {
	path := "/v2/integration/audience"
	var out Audience
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// SetPartner — Replace your platform's mandatory audience rules.
func (s AudienceService) SetPartner(ctx context.Context, input AudienceWrite) (*Audience, error) {
	path := "/v2/integration/audience"
	var out Audience
	err := s.client.do(ctx, http.MethodPut, path, input, &out)
	return &out, err
}

// GetMember — Read one of your members' additional audience rules.
func (s AudienceService) GetMember(ctx context.Context, localID string) (*Audience, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/audience"
	var out Audience
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// SetMember — Replace one member's additional audience rules.
func (s AudienceService) SetMember(ctx context.Context, localID string, input AudienceWrite) (*Audience, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/audience"
	var out Audience
	err := s.client.do(ctx, http.MethodPut, path, input, &out)
	return &out, err
}

// Get — Read your platform's exchange settings.
func (s ExchangeService) Get(ctx context.Context) (*ExchangeSettings, error) {
	path := "/v2/integration/exchange"
	var out ExchangeSettings
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// Set — Replace the list of platforms allowed to exchange profiles with yours.
func (s ExchangeService) Set(ctx context.Context, input ExchangeWrite) (*ExchangeSettings, error) {
	path := "/v2/integration/exchange"
	var out ExchangeSettings
	err := s.client.do(ctx, http.MethodPut, path, input, &out)
	return &out, err
}

// Submit — Record a single like or pass with a durable receipt.
func (s ReactionsService) Submit(ctx context.Context, input ReactionOperation) (*ReactionReceipt, error) {
	path := "/v2/reaction-operations"
	var out ReactionReceipt
	err := s.client.do(ctx, http.MethodPost, path, input, &out)
	return &out, err
}

// Receipt — Look up a committed reaction without submitting it again.
func (s ReactionsService) Receipt(ctx context.Context, id string) (*ReactionReceipt, error) {
	if id == "" || id == "." || id == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/reaction-operations/" + url.PathEscape(id)
	var out ReactionReceipt
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// Summaries — Reconcile your own profiles in this environment.
func (s MembersService) Summaries(ctx context.Context, filters MemberFilters) (*MemberSummaries, error) {
	path := "/v2/members"
	q := url.Values{}
	if filters.Network != nil {
		q.Set("network", strconv.FormatBool(*filters.Network))
	}
	if filters.Limit != nil {
		q.Set("limit", strconv.FormatInt(*filters.Limit, 10))
	}
	if filters.Cursor != "" {
		q.Set("cursor", filters.Cursor)
	}
	if filters.Since != "" {
		q.Set("since", filters.Since)
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out MemberSummaries
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// Status — Check the current moderation decision for your own member.
func (s MembersService) Status(ctx context.Context, localID string) (*MemberStatus, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/status"
	// Decode the optional hint separately. Even an invalid hint must not
	// hide a valid moderation decision from the owner.
	var out struct {
		MemberStatus
		Advice json.RawMessage `json:"cover_advice"`
	}
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	if err == nil && len(out.Advice) != 0 {
		var hint CoverAdvice
		if json.Unmarshal(out.Advice, &hint) == nil && hint.Position > 0 && hint.URL != "" {
			switch hint.Reason {
			case CoverNoFace, CoverMultipleFaces, CoverTooSmall, CoverInvalid:
				out.CoverAdvice = &hint
			}
		}
	}
	return &out.MemberStatus, err
}

// Counters — Counts for the home screen without downloading profiles or conversations.
func (s MembersService) Counters(ctx context.Context, localID string) (*MemberCounters, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/counters"
	var out MemberCounters
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// Incoming — Open a like notification or find the resulting match.
func (s LikesService) Incoming(ctx context.Context, localID string, networkID string) (*IncomingLikeResult, error) {
	if localID == "" || localID == "." || localID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	if networkID == "" || networkID == "." || networkID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/members/" + url.PathEscape(localID) + "/likes/" + url.PathEscape(networkID)
	var out IncomingLikeResult
	err := s.client.request(ctx, http.MethodGet, path, nil, &out, false, profileCardHeaders(ctx))
	return &out, err
}

// Get — Get one open match for a participant.
func (s MatchesService) Get(ctx context.Context, matchID string, localID string) (*MatchDetails, error) {
	if matchID == "" || matchID == "." || matchID == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/matches/" + url.PathEscape(matchID)
	path += "?" + url.Values{"local_id": {localID}}.Encode()
	var out MatchDetails
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return &out, err
}

// Dispute — Request manual review at the user’s request.
func (s PhotosService) Dispute(ctx context.Context, id string) (*PhotoCheck, error) {
	if id == "" || id == "." || id == ".." {
		return nil, errors.New("pereval: invalid path segment")
	}
	path := "/v2/photo-checks/" + url.PathEscape(id) + "/dispute"
	var out PhotoCheck
	err := s.client.do(ctx, http.MethodPost, path, nil, &out)
	return &out, err
}

// Page returns the full response. Supports direction, count_only, limit and cursor.
func (s LikesService) Page(ctx context.Context, localID string, filters url.Values) (map[string]any, error) {
	path := "/v2/members/" + url.PathEscape(localID) + "/likes?" + filters.Encode()
	var out map[string]any
	err := s.client.request(ctx, http.MethodGet, path, nil, &out, false, profileCardHeaders(ctx))
	return out, err
}

// Page returns the full response. Supports include=last_message, limit and cursor.
func (s MatchesService) Page(ctx context.Context, localID string, filters url.Values) (map[string]any, error) {
	path := "/v2/members/" + url.PathEscape(localID) + "/matches?" + filters.Encode()
	var out map[string]any
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// Page returns the full response. Supports local_id, include, before, after and limit.
func (s MessagesService) Page(ctx context.Context, matchID string, filters url.Values) (map[string]any, error) {
	path := "/v2/matches/" + url.PathEscape(matchID) + "/messages?" + filters.Encode()
	var out map[string]any
	err := s.client.do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

type deletionHeaders struct {
	id      string
	ignored bool
}

// RemoveWithOptions accepts network_id, requested_at and reason. A 204 response
// carries either deletion_id or ignored=true in the deletion headers.
func (s MembersService) RemoveWithOptions(ctx context.Context, localID string, filters url.Values) (map[string]any, error) {
	path := "/v2/members/" + url.PathEscape(localID) + "?" + filters.Encode()
	var info deletionHeaders
	if err := s.client.do(ctx, http.MethodDelete, path, nil, &info); err != nil {
		return nil, err
	}
	result := map[string]any{}
	if info.ignored {
		result["ignored"] = true
	} else if info.id != "" {
		result["deletion_id"] = info.id
	}
	return result, nil
}

// WithdrawWithOptions returns the full response. Supports local_id and include=profile.
func (s LikesService) WithdrawWithOptions(ctx context.Context, networkID string, filters url.Values, actionRef string) (map[string]any, error) {
	path := "/v2/likes/" + url.PathEscape(networkID) + "?" + filters.Encode()
	var out map[string]any
	err := s.client.action(ctx, http.MethodDelete, path, nil, &out, actionRef)
	return out, err
}

// UndoDislikeWithOptions returns the full response. Supports local_id and include=profile.
func (s LikesService) UndoDislikeWithOptions(ctx context.Context, networkID string, filters url.Values, actionRef string) (map[string]any, error) {
	path := "/v2/dislikes/" + url.PathEscape(networkID) + "?" + filters.Encode()
	var out map[string]any
	err := s.client.action(ctx, http.MethodDelete, path, nil, &out, actionRef)
	return out, err
}

// DislikePartial returns the full response. Request per-item results for a batch of passes.
func (s LikesService) DislikePartial(ctx context.Context, pairs []Pair) (map[string]any, error) {
	path := "/v2/dislikes?partial=true"
	var out map[string]any
	err := s.client.do(ctx, http.MethodPost, path, map[string][]Pair{"items": pairs}, &out)
	return out, err
}
