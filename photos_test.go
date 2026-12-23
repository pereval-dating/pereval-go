package pereval

import (
	"context"
	"net/http"
	"testing"
)

func TestPhoto(t *testing.T) {
	for _, mime := range []string{"image/jpeg", "text/html"} {
		c := fixture(t, "GET", "/v2/members/42/photos/n/key", 200, "photo", nil)
		rt := c.HTTP.Transport
		c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
			resp, err := rt.RoundTrip(r)
			resp.Header.Set("Content-Type", mime)
			return resp, err
		})
		data, typ, err := c.Photos.Browse(context.Background(), "42", "n", "key")
		if mime == "image/jpeg" {
			if err != nil || typ != mime || string(data) != "photo" {
				t.Fatal(typ, err)
			}
		} else if err == nil {
			t.Fatal("unexpected MIME accepted")
		}
	}
}

func TestChecks(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/v2/photo-checks", 200, `{"id":"c"}`, field(t, "ref", "r"))
	check, err := c.Photos.CreateCheck(ctx, "r", "en", "https://example.org", []CheckPhoto{{ID: "1", URL: "https://example.org/1"}})
	if err != nil || check.ID != "c" {
		t.Fatal(check, err)
	}
	c = fixture(t, "GET", "/v2/photo-checks/c", 200, `{"attempts":1,"photos":[{"id":"1","url":"u","verdict":"ok"}]}`, nil)
	if result, err := c.Photos.GetCheck(ctx, "c"); err != nil || result.Attempts != 1 || len(result.Photos) != 1 || result.Photos[0].URL != "u" {
		t.Fatal(result, err)
	}
}
