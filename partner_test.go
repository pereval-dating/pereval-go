package pereval

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

// Use the same HTTP transport and authentication checks as existing methods.
func TestPartnerOperations(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		method, path string
		call         func(*Client) error
	}{
		{"GET", "/v2/integration/attribute-definitions", func(c *Client) error { _, err := c.Attributes.Definitions(ctx); return err }},
		{"GET", "/v2/integration/attribute-catalogs?partner_id=partner", func(c *Client) error { _, err := c.Attributes.Catalogs(ctx, "partner"); return err }},
		{"GET", "/v2/integration/attributes", func(c *Client) error { _, err := c.Attributes.GetCatalog(ctx); return err }},
		{"PUT", "/v2/integration/attributes", func(c *Client) error { _, err := c.Attributes.SetCatalog(ctx, AttributeCatalog{}); return err }},
		{"GET", "/v2/integration/attribute-mappings", func(c *Client) error { _, err := c.Attributes.GetMappings(ctx); return err }},
		{"PUT", "/v2/integration/attribute-mappings", func(c *Client) error { _, err := c.Attributes.SetMappings(ctx, MappingConfig{}); return err }},
		{"POST", "/v2/integration/attribute-mappings/preview", func(c *Client) error { _, err := c.Attributes.Preview(ctx, MappingPreview{}); return err }},
		{"GET", "/v2/members/id/attributes", func(c *Client) error { _, err := c.Attributes.GetAnswers(ctx, "id"); return err }},
		{"PUT", "/v2/members/id/attributes", func(c *Client) error { _, err := c.Attributes.SetAnswers(ctx, "id", AttributeAnswers{}); return err }},
		{"POST", "/v2/members/id/attribute-feed", func(c *Client) error {
			_, err := c.Attributes.Feed(ctx, "id", AttributeFeedRequest{}, "page")
			return err
		}},
		{"GET", "/v2/integration/audience", func(c *Client) error { _, err := c.Audience.GetPartner(ctx); return err }},
		{"PUT", "/v2/integration/audience", func(c *Client) error { _, err := c.Audience.SetPartner(ctx, AudienceWrite{}); return err }},
		{"GET", "/v2/members/id/audience", func(c *Client) error { _, err := c.Audience.GetMember(ctx, "id"); return err }},
		{"PUT", "/v2/members/id/audience", func(c *Client) error { _, err := c.Audience.SetMember(ctx, "id", AudienceWrite{}); return err }},
		{"GET", "/v2/integration/exchange", func(c *Client) error { _, err := c.Exchange.Get(ctx); return err }},
		{"PUT", "/v2/integration/exchange", func(c *Client) error { _, err := c.Exchange.Set(ctx, ExchangeWrite{}); return err }},
		{"POST", "/v2/reaction-operations", func(c *Client) error { _, err := c.Reactions.Submit(ctx, ReactionOperation{}); return err }},
		{"GET", "/v2/reaction-operations/id", func(c *Client) error { _, err := c.Reactions.Receipt(ctx, "id"); return err }},
		{"GET", "/v2/members", func(c *Client) error { _, err := c.Members.Summaries(ctx, MemberFilters{}); return err }},
		{"GET", "/v2/members/id/status", func(c *Client) error { _, err := c.Members.Status(ctx, "id"); return err }},
		{"GET", "/v2/members/id/counters", func(c *Client) error { _, err := c.Members.Counters(ctx, "id"); return err }},
		{"GET", "/v2/members/id/likes/id", func(c *Client) error { _, err := c.Likes.Incoming(ctx, "id", "id"); return err }},
		{"GET", "/v2/matches/id?local_id=001", func(c *Client) error { _, err := c.Matches.Get(ctx, "id", "001"); return err }},
		{"POST", "/v2/photo-checks/id/dispute", func(c *Client) error { _, err := c.Photos.Dispute(ctx, "id"); return err }},
		{"PATCH", "/v2/members/id", func(c *Client) error { _, err := c.Members.Patch(ctx, "id", map[string]any{}); return err }},
		{"GET", "/v2/members/id/blocks", func(c *Client) error { _, err := c.Moderation.Blocks(ctx, "id", ""); return err }},
		{"DELETE", "/v2/members/id/blocks/id", func(c *Client) error { return c.Moderation.Unblock(ctx, "id", "id") }},
		{"GET", "/v2/moderation/member?local_id=001", func(c *Client) error { _, err := c.Moderation.Member(ctx, "001"); return err }},
		{"POST", "/v2/moderation/member", func(c *Client) error { return c.Moderation.MemberAction(ctx, map[string]any{}) }},
		{"POST", "/v2/moderation/cases/id/evidence", func(c *Client) error { _, err := c.Moderation.Evidence(ctx, "id"); return err }},
		{"POST", "/v2/moderation/cases/id/materials/id", func(c *Client) error { _, err := c.Moderation.Material(ctx, "id", "id"); return err }},
		{"POST", "/v2/moderation/actions", func(c *Client) error { return c.Moderation.Act(ctx, map[string]any{}) }},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			c := fixture(t, tc.method, tc.path, 200, "{}", nil)
			if err := tc.call(c); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAttributeFeedAndReplacement(t *testing.T) {
	ctx := context.Background()
	no := false
	c := fixture(t, "POST", "/v2/members/a%2Fb/attribute-feed", 200, `{"items":[{"network_id":"peer","attributes":[],"can_like":false}],"next_cursor":"more","remaining_today":0}`, func(r *http.Request) {
		if r.Header.Get("X-Feed-Request-Ref") != "page" {
			t.Fatal("missing idempotency reference")
		}
		var got map[string]any
		var want map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(`{"include_view_only":true,"conditions":[{"field":"smoking","version":1,"unknown":"exclude","equals":false}]}`), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatal(got)
		}
	})
	yes := true
	page, err := c.Attributes.Feed(ctx, "a/b", AttributeFeedRequest{IncludeViewOnly: &yes, Conditions: []AttributeCondition{{Field: "smoking", Version: 1, Unknown: "exclude", Equals: &no}}}, "page")
	if err != nil || len(page.Items) != 1 || page.Items[0].NetworkID != "peer" || page.Items[0].CanLike == nil || *page.Items[0].CanLike || page.NextCursor != "more" {
		t.Fatal(page, err)
	}
	c = fixture(t, "PUT", "/v2/integration/audience", 409, `{"error":"revision_conflict","message":"stale"}`, func(r *http.Request) {
		var body AudienceWrite
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !body.Confirm || body.Rules == nil || len(body.Rules) != 0 || body.Revision != 0 {
			t.Fatal(body, err)
		}
	})
	if _, err = c.Audience.SetPartner(ctx, AudienceWrite{Confirm: true, Rules: []AudienceRule{}}); err == nil || err.(*Error).Code != "revision_conflict" {
		t.Fatal(err)
	}
	c = fixture(t, "GET", "/v2/members?network=false", 200, `{"items":[{"local_id":"001","deleted":true}],"sync_at":"2026-12-28T12:00:00Z"}`, nil)
	res, err := c.Members.Summaries(ctx, MemberFilters{Network: &no})
	if err != nil || len(res.Items) != 1 || res.Items[0].Deleted == nil || !*res.Items[0].Deleted {
		t.Fatal(res, err)
	}
}

func TestPartnerOptions(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v2/members/001/likes?count_only=false&cursor=a%2Bb", 200, `{"next_cursor":"page2"}`, nil)
	page, err := c.Likes.Page(ctx, "001", url.Values{"count_only": {"false"}, "cursor": {"a+b"}})
	if err != nil || page["next_cursor"] != "page2" {
		t.Fatalf("likes: %v %v", page, err)
	}
	c = fixture(t, "DELETE", "/v2/likes/peer?include=profile&local_id=001", 204, "", func(r *http.Request) {
		if r.Header.Get("X-Action-Ref") != "action-1" {
			t.Error("missing action reference")
		}
	})
	_, err = c.Likes.WithdrawWithOptions(ctx, "peer", url.Values{"local_id": {"001"}, "include": {"profile"}}, "action-1")
	if err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "POST", "/v2/dislikes?partial=true", 200, `{"items":[]}`, nil)
	if _, err = c.Likes.DislikePartial(ctx, []Pair{}); err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "GET", "/v2/members/001/photos/peer/key?size=small", 200, "image", nil)
	rt := c.HTTP.Transport
	c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
		resp, err := rt.RoundTrip(r)
		resp.Header.Set("Content-Type", "image/jpeg")
		return resp, err
	})
	if _, _, err = c.Photos.BrowseSize(ctx, "001", "peer", "key", "small"); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Members.Upsert(ctx, "001", &Member{PreferredGenders: []string{}}); err == nil {
		t.Fatal("empty list silently skipped")
	}
}

func TestDeletionHeadersAndMemberRecovery(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		header, value, key string
		want               any
	}{
		{"X-Deletion-Ignored", "true", "ignored", true},
		{"X-Deletion-ID", "del", "deletion_id", "del"},
	} {
		c := fixture(t, "DELETE", "/v2/members/001?reason=account_deleted", 204, "", nil)
		rt := c.HTTP.Transport
		c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
			resp, err := rt.RoundTrip(r)
			resp.Header.Set(tc.header, tc.value)
			return resp, err
		})
		result, err := c.Members.RemoveWithOptions(ctx, "001", url.Values{"reason": {"account_deleted"}})
		if err != nil || result[tc.key] != tc.want || len(result) != 1 {
			t.Fatal(result, err)
		}
	}
	c := fixture(t, "PUT", "/v2/members/001", 409, `{"error":"member_deleted","deletion_id":"del","field":"birth_date","reason":"required","subject":"sender"}`, nil)
	_, err := c.Members.Upsert(ctx, "001", &Member{})
	e, ok := err.(*Error)
	if !ok || e.DeletionID != "del" || e.Field != "birth_date" || e.Reason != "required" || e.Subject != "sender" {
		t.Fatal(err)
	}
	c = fixture(t, "PUT", "/v2/members/001", 200, `{"resume_required":true,"network_id":"n"}`, nil)
	result, err := c.Members.Upsert(ctx, "001", &Member{})
	if err != nil || !result.ResumeRequired {
		t.Fatal(result, err)
	}
}

func TestProfileAndChatResponseFields(t *testing.T) {
	var p Profile
	if err := json.Unmarshal([]byte(`{"avatar_path":"a","photo_paths":["a"],"verified_photo_indexes":[0],"liked_you":true}`), &p); err != nil || p.AvatarPath != "a" || !p.LikedYou || len(p.PhotoPaths) != 1 || len(p.VerifiedPhotoIndexes) != 1 {
		t.Fatal(p, err)
	}
	var m Match
	if err := json.Unmarshal([]byte(`{"unread_count":0,"last_message":{"outgoing":true,"match_id":"match","message_id":"msg"}}`), &m); err != nil || m.UnreadCount == nil || m.LastMessage == nil || !m.LastMessage.Outgoing || m.LastMessage.MatchID != "match" || m.LastMessage.MessageID != "msg" {
		t.Fatal(m, err)
	}
}
