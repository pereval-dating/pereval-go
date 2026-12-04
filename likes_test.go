package pereval

import (
	"context"
	"net/http"
	"testing"
)

func TestActions(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/v1/likes", 200, `{"matched":true,"match_id":"m1"}`, func(r *http.Request) {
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
		if err := tc.call(fixture(t, tc.method, "/v1/"+tc.path, 204, "", nil)); err != nil {
			t.Fatal(tc.path, err)
		}
	}
}

func TestLikesList(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v1/members/a%20b/likes?limit=3", 200, `{"items":[{"from":{"network_id":"n","super_like":{"lang":"fr"}}}]}`, nil)
	likes, err := c.Likes.List(ctx, "a b", 3)
	if err != nil || len(likes) != 1 || likes[0].From.SuperLike.Lang != "fr" {
		t.Fatal(likes, err)
	}
}

func TestDislikeBatch(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/v1/dislikes", 204, "", nil)
	if err := c.Likes.DislikeBatch(ctx, []Pair{{From: "a", To: "n"}}); err != nil {
		t.Fatal(err)
	}
}
