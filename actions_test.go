package pereval

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

func actionBody(t *testing.T, want string) func(*http.Request) {
	t.Helper()
	return func(r *http.Request) {
		var got, expected any
		if json.NewDecoder(r.Body).Decode(&got) != nil || json.Unmarshal([]byte(want), &expected) != nil || !reflect.DeepEqual(got, expected) {
			t.Fatalf("expected %s, got %v", want, got)
		}
	}
}

func TestWorldAndActions(t *testing.T) {
	ctx := context.Background()
	const profile = `{"items":[{"intents":["casual"],"actions":{"like":{"enabled":false},"superlike":{"enabled":true,"message_visibility":"after_match"}}}]}`
	c := fixture(t, "GET", "/v2/members/a/feed?countries=DE%2CFR&limit=5&scope=world", 200, profile, nil)
	if _, err := c.Feed.List(ctx, "a", FeedParams{Intent: "casual"}); !errors.Is(err, ErrIntentRemoved) {
		t.Fatal(err)
	}
	if _, err := c.Feed.List(ctx, "a", FeedParams{Countries: []string{}}); err == nil {
		t.Fatal("empty list")
	}
	if _, err := c.Attributes.Feed(ctx, "a", AttributeFeedRequest{Countries: []string{}}, ""); err == nil {
		t.Fatal("empty list")
	}
	p, err := c.Feed.List(ctx, "a", FeedParams{Countries: []string{"DE", "FR"}, Scope: "world", Limit: 5})
	if err != nil || len(p.Items) != 1 || len(p.Items[0].Intents) != 1 || p.Items[0].Intents[0] != "casual" {
		t.Fatal(p, err)
	}
	a := p.Items[0].Actions
	if a == nil || a.Like.Enabled || !a.Superlike.Enabled || a.Superlike.MessageVisibility != "after_match" {
		t.Fatal(a)
	}
	c = fixture(t, "POST", "/v2/members/a/attribute-feed", 200, profile, actionBody(t, `{"countries":["DE","FR"],"scope":"world"}`))
	f, err := c.Attributes.Feed(ctx, "a", AttributeFeedRequest{Countries: []string{"DE", "FR"}, Scope: "world"}, "")
	if err != nil || len(f.Items) != 1 || !reflect.DeepEqual(f.Items[0].Actions, a) {
		t.Fatal(f, err)
	}
	off := false
	c = fixture(t, "PUT", "/v2/integration/audience", 200, "{}", actionBody(t, `{"rules":[{"mode":"strict","until":"match","member_countries":["DE"]},{"mode":"strict","until":"continuous","same_country":false}],"revision":0,"confirm":true}`))
	if _, err := c.Audience.SetPartner(ctx, AudienceWrite{Rules: []AudienceRule{{Mode: "strict", Until: "match", MemberCountries: []string{"DE"}}, {Mode: "strict", Until: "continuous", SameCountry: &off}}, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "PATCH", "/v2/integration", 200, "{}", actionBody(t, `{"superlikes":{"send_enabled":false,"message_visibility":"after_match"}}`))
	if _, err := c.Integration.Update(ctx, IntegrationUpdate{Superlikes: &ReactionSetting{SendEnabled: &off, MessageVisibility: "after_match"}}); err != nil {
		t.Fatal(err)
	}
}

func TestMemberActions(t *testing.T) {
	ctx := context.Background()
	const path = "/v2/members/a%20b/actions"
	const body = `{"network_id":"n","revision":0,"actions":{"likes":{"enabled":false}}}`
	c := fixture(t, "GET", path, 200, body, nil)
	current, err := c.Actions.GetMember(ctx, "a b")
	if err != nil || current.Actions.Likes == nil || current.Actions.Likes.Enabled == nil || *current.Actions.Likes.Enabled {
		t.Fatal(current, err)
	}
	c = fixture(t, "PUT", path, 200, body, actionBody(t, body))
	if _, err = c.Actions.SetMember(ctx, "a b", *current); err != nil {
		t.Fatal(err)
	}
	current.Actions = ActionSettings{}
	c = fixture(t, "PUT", path, 409, `{"error":"conflict"}`, actionBody(t, `{"network_id":"n","revision":0,"actions":{}}`))
	var api *Error
	if _, err = c.Actions.SetMember(ctx, "a b", *current); !errors.As(err, &api) || api.Status != 409 {
		t.Fatal(err)
	}
}

func TestPaidSuperlikes(t *testing.T) {
	ctx := context.Background()
	const path = "/v2/commerce/superlikes"
	const body = `{"local_id":"a","network_id":"n","super":true,"message":"Hi","require_message_visibility":"after_match"}`
	req := LikeRequest{LocalID: "a", NetworkID: "n", Super: true, Message: "Hi", RequireMessageVisibility: "after_match", ActionRef: "sl-1"}
	check := func(want string) func(*http.Request) {
		return func(r *http.Request) {
			if r.Header.Get("X-Action-Ref") != "sl-1" {
				t.Fatal("action ref")
			}
			actionBody(t, want)(r)
		}
	}
	c := fixture(t, "POST", "/v2/likes", 200, `{"matched":false}`, check(body))
	if _, err := c.Likes.Create(ctx, req); err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "POST", path, 200, `{"matched":false}`, check(body))
	if _, err := c.Commerce.SendSuperlike(ctx, LikeRequest{}); err == nil {
		t.Fatal("expected super")
	}
	if _, err := c.Commerce.ResolveSuperlike(ctx, ""); err == nil {
		t.Fatal("missing reference")
	}
	c.CommerceKey = ""
	if _, err := c.Commerce.SendSuperlike(ctx, req); err == nil {
		t.Fatal("missing key")
	}
	c.CommerceKey = "test-commerce"
	if r, err := c.Commerce.SendSuperlike(ctx, req); err != nil || r.Matched {
		t.Fatal(r, err)
	}
	c = fixture(t, "POST", path+"/resolve", 200, `{"status":"applied","matched":true,"match_id":"38be9161-d39a-462f-bf11-816fede56114"}`, check("{}"))
	if r, err := c.Commerce.ResolveSuperlike(ctx, req.ActionRef); err != nil || r.Status != "applied" || !*r.Matched {
		t.Fatal(r, err)
	}
	c = fixture(t, "POST", path+"/resolve", 200, `{"status":"cancelled"}`, check("{}"))
	if r, err := c.Commerce.ResolveSuperlike(ctx, req.ActionRef); err != nil || r.Status != "cancelled" || r.Matched != nil {
		t.Fatal(r, err)
	}
	c = fixture(t, "POST", path, 422, `{"error":"action_unavailable","subject":"target"}`, nil)
	var api *Error
	if _, err := c.Commerce.SendSuperlike(ctx, req); !errors.As(err, &api) || api.Status != 422 || api.Code != "action_unavailable" || api.Subject != "target" {
		t.Fatal(err)
	}
	for _, bad := range []string{"{}", `{"matched":null}`, `{"matched":true}`, `{"matched":true,"match_id":"bad"}`, `{"matched":false,"match_id":null}`, `{"status":"applied","matched":false}`} {
		c = fixture(t, "POST", path, 200, bad, nil)
		if _, err := c.Commerce.SendSuperlike(ctx, req); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{"{}", `{"status":"other"}`, `{"status":"applied"}`, `{"status":"cancelled","matched":false}`, `{"status":"applied","matched":true}`, `{"status":"applied","matched":false,"match_id":"bad"}`} {
		c = fixture(t, "POST", path+"/resolve", 200, bad, nil)
		if _, err := c.Commerce.ResolveSuperlike(ctx, req.ActionRef); err == nil {
			t.Fatal(bad)
		}
	}
	c = fixture(t, "POST", path+"/resolve", 202, `{"status":"cancelled"}`, nil)
	if _, err := c.Commerce.ResolveSuperlike(ctx, req.ActionRef); err == nil {
		t.Fatal("202")
	}
}
