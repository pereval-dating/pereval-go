package pereval

import (
	"context"
	"testing"
)

func TestEvents(t *testing.T) {
	c := fixture(t, "GET", "/v1/events?after=7&limit=100", 200, `{"items":[{"seq":9,"id":"evt_a","type":"new.kind","created_at":"2026-12-01T01:02:03Z","data":{"x":1}}],"next_after":9}`, nil)
	for _, limit := range []int{-1, 501} {
		if _, err := c.Events.List(context.Background(), 7, limit); err == nil {
			t.Fatal(limit)
		}
	}
	p, err := c.Events.List(context.Background(), 7, 0)
	if err != nil || len(p.Items) != 1 || p.Items[0].Seq != 9 || p.NextAfter != 9 || string(p.Items[0].Data) != `{"x":1}` {
		t.Fatal(p, err)
	}
}
