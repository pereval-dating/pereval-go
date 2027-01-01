package pereval

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func fixture(t *testing.T, method, path string, status int, response string, check func(*http.Request)) *Client {
	t.Helper()
	c, err := New("https://api.example.org/", "test")
	if err != nil {
		t.Fatal(err)
	}
	c.MCPKey = "test-mcp"
	c.CommerceKey = "test-commerce"
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("got %d calls, expected one", calls)
		}
	})
	c.HTTP = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		t.Logf("route %s %s", r.Method, r.URL.EscapedPath())
		auth := "Bearer test"
		if path == "/mcp" {
			auth = "Bearer test-mcp"
		}
		if path == "/healthz" || path == "/readyz" {
			auth = ""
		}
		if r.Method != method || r.URL.RequestURI() != path || r.Header.Get("Authorization") != auth {
			t.Fatalf("unexpected %s %s", r.Method, r.URL)
		}
		if (path == "/v2/commerce/orders" || path == "/v2/commerce/superlikes" || path == "/v2/commerce/superlikes/resolve") != (r.Header.Get("X-Commerce-Key") == "test-commerce") {
			t.Fatal("incorrect commerce header")
		}
		if check != nil {
			check(r)
		}
		h := http.Header{}
		if status == 302 {
			h.Set("Location", "/redirect")
		}
		return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(response)), Request: r}, nil
	})}
	return c
}

func TestNew(t *testing.T) {
	for _, url := range []string{"", "http://example.org", "https://example.org/?x=1", "https://a@b"} {
		if _, err := New(url, "test"); err == nil {
			t.Fatal(url)
		}
	}
	if _, err := New("https://example.org", ""); err == nil {
		t.Fatal("missing key")
	}
}

func field(t *testing.T, key, want string) func(*http.Request) {
	return func(r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body[key] != want {
			t.Fatal(body, err)
		}
	}
}
