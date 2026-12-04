package pereval

import (
	"context"
	"testing"
)

func TestMatchesList(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v1/members/1/matches", 200, `{"items":[{"match_id":"m","with":{"network_id":"n"},"frozen":true}]}`, nil)
	matches, err := c.Matches.List(ctx, "1")
	if err != nil || len(matches) != 1 || matches[0].With.NetworkID != "n" || !matches[0].Frozen {
		t.Fatal(matches, err)
	}
}

func TestMatchesActions(t *testing.T) {
	ctx := context.Background()
	{
		c := fixture(t, "POST", "/v1/matches/m1/clear", 204, "", nil)
		if err := c.Matches.ClearHistory(ctx, "m1", "42"); err != nil {
			t.Fatal(err)
		}
	}
	{
		c := fixture(t, "DELETE", "/v1/matches/m1?by=42&cooldown_days=3&erase=true", 204, "", nil)
		if err := c.Matches.End(ctx, EndMatchRequest{MatchID: "m1", By: "42", Erase: true, CooldownDays: 3}); err != nil {
			t.Fatal(err)
		}
	}
}
