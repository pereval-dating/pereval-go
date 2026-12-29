package pereval

import (
	"context"
	"net/http"
	"testing"
)

func TestActions(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/v2/likes", 200, `{"matched":true,"match_id":"m1"}`, func(r *http.Request) {
		if r.Header.Get("X-Action-Ref") != "a1" {
			t.Fatal("action ref")
		}
		field(t, "message", "hello")(r)
	})
	match, err := c.Likes.Create(ctx, LikeRequest{From: "42", To: "n", Super: true, Message: "hello", ActionRef: "a1"})
	if err != nil || !match.Matched || match.MatchID != "m1" {
		t.Fatal(match, err)
	}
	for _, tc := range []struct {
		method, path string
		call         func(*Client) error
	}{
		{"DELETE", "likes/n?from=42", func(c *Client) error { return c.Likes.Withdraw(ctx, "42", "n", "") }},
		{"DELETE", "dislikes/n?from=42", func(c *Client) error { return c.Likes.UndoDislike(ctx, "42", "n", "") }},
		{"POST", "dislikes", func(c *Client) error { return c.Likes.Dislike(ctx, "42", "n") }},
	} {
		if err := tc.call(fixture(t, tc.method, "/v2/"+tc.path, 204, "", nil)); err != nil {
			t.Fatal(tc.path, err)
		}
	}
}

func TestLikesList(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v2/members/a%20b/likes?limit=3", 200, `{"items":[{"from":{"network_id":"n","super_like":{"lang":"fr"}}}]}`, nil)
	likes, err := c.Likes.List(ctx, "a b", 3)
	if err != nil || len(likes) != 1 || likes[0].From.SuperLike.Lang != "fr" {
		t.Fatal(likes, err)
	}
}

func TestDislikeBatch(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/v2/dislikes", 204, "", nil)
	if err := c.Likes.DislikeBatch(ctx, []Pair{{From: "a", To: "n"}}); err != nil {
		t.Fatal(err)
	}
}

func TestIncomingPageActions(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v2/members/a/likes?cursor=a%2Bb&direction=incoming&limit=100", 200, `{"total":102,"next_cursor":"end","items":[{"super":true,"from":{"network_id":"n","actions":{"like":{"enabled":false},"superlike":{"enabled":true,"message_visibility":"unknown"}}}}]}`, nil)
	p, err := c.Likes.IncomingPage(ctx, "a", 100, "a+b")
	if err != nil || p.Total != 102 || p.NextCursor != "end" || len(p.Items) != 1 || !p.Items[0].Super || p.Items[0].From.Actions == nil || p.Items[0].From.Actions.Like.Enabled || !p.Items[0].From.Actions.Superlike.Enabled {
		t.Fatal(p, err)
	}
	c = fixture(t, "GET", "/v2/members/a/likes?direction=incoming", 200, `{"total":0,"items":[]}`, nil)
	if p, err = c.Likes.IncomingPage(ctx, "a", 0, ""); err != nil || len(p.Items) != 0 {
		t.Fatal(p, err)
	}
	c = fixture(t, "GET", "/v2/members/a/likes?direction=incoming", 200, `{"total":1}`, nil)
	if _, err = c.Likes.IncomingPage(ctx, "a", 0, ""); err == nil {
		t.Fatal("missing items accepted")
	}
}
