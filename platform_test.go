package pereval

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestPlatformModeration(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/v2/moderation/cases/q/materials/i/context", 200, "{}", field(t, "reason", "verify"))
	if _, err := c.Moderation.Context(ctx, "q", "i", "verify"); err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "POST", "/v2/matches/m/read", 204, "", func(r *http.Request) {
		var v map[string]any
		if err := json.NewDecoder(r.Body).Decode(&v); err != nil || v["share"] != false || v["local_id"] != "001" {
			t.Fatal(v, err)
		}
	})
	if err := c.Messages.MarkReadWithSharing(ctx, "m", "001", "msg", false); err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "DELETE", "/v2/matches/m/messages/msg?local_id=001", 204, "", nil)
	if err := c.Messages.Remove(ctx, "m", "msg", "001"); err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "GET", "/v2/moderation/cases?offset=50&state=open", 401, `{"error":"platform_paused"}`, nil)
	if _, err := c.Moderation.Cases(ctx, "open", 50); err == nil || err.(*Error).Code != "platform_paused" {
		t.Fatal(err)
	}
}
func TestOptionalConsentDate(t *testing.T) {
	c := Consent{Network: true}
	b, err := json.Marshal(c)
	if err != nil || strings.Contains(string(b), "given_at") || !strings.Contains(string(b), `"network":true`) {
		t.Fatal(string(b), err)
	}
	c.GivenAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	b, err = json.Marshal(c)
	if err != nil || !strings.Contains(string(b), `"given_at":"2026-01-01T00:00:00Z"`) {
		t.Fatal(string(b), err)
	}
}
