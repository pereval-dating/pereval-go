package pereval

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestExtensions(t *testing.T) {
	var trace, logs bytes.Buffer
	layer := func(name string) Middleware {
		return func(next http.RoundTripper) http.RoundTripper {
			return RoundTripFunc(func(r *http.Request) (*http.Response, error) {
				trace.WriteString(name)
				defer trace.WriteString("/" + name)
				return next.RoundTrip(r)
			})
		}
	}
	base := &http.Client{Timeout: 7 * time.Second, Transport: RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		trace.WriteString("-")
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok")), Header: http.Header{"Content-Type": {"image/png"}}}, nil
	})}
	l := slog.New(slog.NewJSONHandler(&logs, nil))
	hc := WrapHTTP(base, SlogLogger(l), layer("A"), layer("B"))
	c := NewClient(Config{BaseURL: "https://example.org", APIKey: "hidden", HTTP: hc})
	if err := c.Health.Ready(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Photos.Browse(context.Background(), "member-id", "peer", "key"); err != nil {
		t.Fatal(err)
	}
	if trace.String() != "AB-/B/AAB-/B/A" || hc == base || base.CheckRedirect != nil || hc.Timeout != base.Timeout {
		t.Fatal(trace.String())
	}
	if strings.Count(logs.String(), "Pereval HTTP") != 2 || strings.Contains(logs.String(), "hidden") || strings.Contains(logs.String(), "member-id") {
		t.Fatal(logs.String())
	}
}
func TestLoggerIsolation(t *testing.T) {
	for _, tc := range []struct {
		code  int
		level slog.Level
	}{{200, slog.LevelInfo}, {422, slog.LevelWarn}, {503, slog.LevelError}, {0, slog.LevelError}} {
		called := false
		wrapped := WrapHTTP(&http.Client{Transport: RoundTripFunc(func(r *http.Request) (*http.Response, error) {
			if tc.code == 0 {
				return nil, context.Canceled
			}
			return &http.Response{StatusCode: tc.code, Body: http.NoBody}, nil
		})}, LoggerFunc(func(ctx context.Context, e LogEntry) {
			called = true
			if e.Status != tc.code || e.Level != tc.level {
				t.Error(e)
			}
			panic("logger")
		}))
		resp, err := wrapped.Get("https://example.org")
		if !called || (err != nil) != (tc.code == 0) {
			t.Fatal(err)
		}
		if resp != nil {
			resp.Body.Close()
		}
	}
}
