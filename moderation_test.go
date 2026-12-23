package pereval

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestModerationActions(t *testing.T) {
	ctx := context.Background()
	{
		c := fixture(t, "POST", "/v2/blocks", 204, "", nil)
		if err := c.Moderation.Block(ctx, BlockRequest{From: "42", To: "n", Erase: true}); err != nil {
			t.Fatal(err)
		}
	}
	{
		c := fixture(t, "POST", "/v2/reports", 204, "", nil)
		if err := c.Moderation.Report(ctx, "42", "n", "spam", ""); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBlockKeepsExplicitEraseChoice(t *testing.T) {
	for _, erase := range []bool{false, true} {
		c := fixture(t, "POST", "/v2/blocks", 204, "", func(r *http.Request) {
			var got map[string]any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil || got["erase"] != erase || got["from"] != "42" || got["to"] != "n" {
				t.Fatal(got, err)
			}
		})
		if err := c.Moderation.Block(context.Background(), BlockRequest{From: "42", To: "n", Erase: erase}); err != nil {
			t.Fatal(err)
		}
	}
}
