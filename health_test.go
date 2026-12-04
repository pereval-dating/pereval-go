package pereval

import (
	"context"
	"testing"
)

func TestHealth(t *testing.T) {
	ctx := context.Background()
	if err := fixture(t, "GET", "/healthz", 200, "ok", nil).Health.Live(ctx); err != nil {
		t.Fatal(err)
	}
	if err := fixture(t, "GET", "/readyz", 503, `{"error":"not_ready"}`, nil).Health.Ready(ctx); err == nil {
		t.Fatal("expected readiness failure")
	}
}
