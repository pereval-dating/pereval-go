package pereval

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestOrder(t *testing.T) {
	c := fixture(t, "POST", "/v2/commerce/orders", 302, "", field(t, "external_order_ref", "partner:42"))
	_, err := c.Commerce.Order(context.Background(), uuid.New(), "partner:42")
	var api *Error
	if !errors.As(err, &api) || api.Status != 302 {
		t.Fatal(err)
	}
}

func TestQuote(t *testing.T) {
	c := fixture(t, "POST", "/v2/commerce/quotes", 422, `{"error":"invalid","message":"unknown sku"}`, field(t, "member", "telegram:42"))
	_, err := c.Commerce.Quote(context.Background(), "telegram:42", "sku", 1)
	var api *Error
	if !errors.As(err, &api) || api.Status != 422 || api.Msg != "unknown sku" || api.Code != "invalid" {
		t.Fatal(err)
	}
}

func TestServices(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v2/commerce/catalog", 200, `{"items":[{"version":2}]}`, nil)
	if catalog, err := c.Commerce.Catalog(ctx); err != nil || len(catalog.Items) != 1 || catalog.Items[0].Version != 2 {
		t.Fatal(catalog, err)
	}
	c = fixture(t, "GET", "/v2/commerce/balance", 200, `{"currency":"TEST","balance":42}`, nil)
	if b, err := c.Commerce.Balance(ctx); err != nil || b.Balance != 42 {
		t.Fatal(b, err)
	}
	c = fixture(t, "PUT", "/v2/commerce/delivery", 200, `{"enabled":true,"version":1}`, field(t, "format", "swipe"))
	if d, err := c.Commerce.SetDelivery(ctx, "swipe", true); err != nil || !d.Enabled || d.Version != 1 {
		t.Fatal(d, err)
	}
	c = fixture(t, "GET", "/v2/members/u/entitlements", 200, `{"items":[{"quantity":3}]}`, nil)
	if g, err := c.Commerce.Grants(ctx, "u"); err != nil || len(g) != 1 || g[0].Quantity != 3 {
		t.Fatal(g, err)
	}
	c = fixture(t, "GET", "/v2/members/u/boost", 200, `{"state":"active"}`, nil)
	if b, err := c.Commerce.Boost(ctx, "u"); err != nil || b.State != "active" {
		t.Fatal(b, err)
	}
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		var v *bool
		if method == "PUT" {
			enabled := true
			v = &enabled
		}
		c = fixture(t, method, "/v2/members/u/incognito", 200, `{"enabled":true}`, nil)
		if ok, err := c.Commerce.Incognito(ctx, "u", v); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
}
