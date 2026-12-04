package pereval

import (
	"context"
	"net/http"
	"testing"
)

func TestFeed(t *testing.T) {
	c := fixture(t, "GET", "/v1/members/user%201/feed?cursor=a%2Bb&limit=5&scope=world&verified_only=true", 200, `{"items":[{"network_id":"n"}],"next_cursor":"b"}`, func(r *http.Request) {
		if r.Header.Get("X-Feed-Request-Ref") != "f1" {
			t.Fatal("missing feed ref")
		}
	})
	p, err := c.Feed.List(context.Background(), "user 1", FeedParams{Limit: 5, Scope: "world", VerifiedOnly: true, Cursor: "a+b", RequestRef: "f1"})
	if err != nil || len(p.Items) != 1 || p.Items[0].NetworkID != "n" || p.NextCursor != "b" {
		t.Fatal(p, err)
	}
}

func TestFeedList(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v1/members/a/feed?age_max=40&age_min=30&gender=female&height_min=160&intent=serious&language=de&limit=10&radius_km=15&scope=nearby", 200, `{"items":[{"promotion":{"kind":"boost"},"verified_by":"partner"}],"remaining_today":14}`, nil)
	f, err := c.Feed.List(ctx, "a", FeedParams{AgeMax: 40, AgeMin: 30, Gender: "female", HeightMin: 160, Intent: "serious", Language: "de", Limit: 10, RadiusKM: 15, Scope: "nearby"})
	if err != nil || f.RemainingToday != 14 || len(f.Items) != 1 || f.Items[0].Promotion.Kind != "boost" {
		t.Fatal(f, err)
	}

}
