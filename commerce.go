package pereval

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
)

// CommerceService manages quotes, orders and entitlements.
type CommerceService struct{ client *Client }

// CommerceProduct describes a service and its quantity limits.
type CommerceProduct struct {
	Version     int64  `json:"version,omitempty"`
	Currency    string `json:"currency,omitempty"`
	SKU         string `json:"sku"`
	Capability  string `json:"capability"`
	Unit        string `json:"unit"`
	UnitPrice   int64  `json:"unit_price"`
	MinQuantity int64  `json:"min_quantity"`
	MaxQuantity int64  `json:"max_quantity"`
	Ready       bool   `json:"fulfillment_ready"`
}

// CommerceCatalog lists available products in the account's currency.
type CommerceCatalog struct {
	Currency string            `json:"currency"`
	TestOnly bool              `json:"test_only"`
	Items    []CommerceProduct `json:"items"`
}

// CommerceQuote locks pricing for the specified quantity until expiry.
type CommerceQuote struct {
	CatalogVersion int64     `json:"catalog_version,omitempty"`
	ID             uuid.UUID `json:"id"`
	MemberID       uuid.UUID `json:"member_id"`
	SKU            string    `json:"sku"`
	Capability     string    `json:"capability"`
	Unit           string    `json:"unit"`
	Quantity       int64     `json:"quantity"`
	UnitPrice      int64     `json:"unit_price"`
	Total          int64     `json:"total"`
	ExpiresAt      time.Time `json:"expires_at"`
	Currency       string    `json:"currency"`
}

// CommerceOrder describes a purchase and its resulting grant.
type CommerceOrder struct {
	CreatedAt  time.Time  `json:"created_at,omitempty"`
	Reference  string     `json:"external_order_ref,omitempty"`
	ID         uuid.UUID  `json:"id"`
	QuoteID    uuid.UUID  `json:"quote_id"`
	Total      int64      `json:"total"`
	Currency   string     `json:"currency"`
	GrantID    uuid.UUID  `json:"grant_id"`
	ValidFrom  time.Time  `json:"valid_from"`
	ValidUntil *time.Time `json:"valid_until"`
}

// CommerceGrant records the entitlement and its usage.
type CommerceGrant struct {
	ID         uuid.UUID  `json:"id"`
	Capability string     `json:"capability"`
	Quantity   int64      `json:"quantity"`
	Used       int64      `json:"used"`
	ValidFrom  time.Time  `json:"valid_from"`
	ValidUntil *time.Time `json:"valid_until"`
	RevokedAt  *time.Time `json:"revoked_at"`
}

// BoostState reports the remaining visibility boost and placement count.
type BoostState struct {
	Until       *time.Time `json:"boost_until,omitempty"`
	Generation  uuid.UUID  `json:"generation"`
	State       string     `json:"state"`
	StartedAt   time.Time  `json:"started_at"`
	RemainingMS int64      `json:"remaining_ms"`
	Placements  int64      `json:"api_placements"`
}

// Incognito reads the current visibility setting when enabled is nil, or updates it otherwise.
func (s CommerceService) Incognito(ctx context.Context, member string, enabled *bool) (bool, error) {
	c := s.client
	var out struct {
		Enabled bool `json:"enabled"`
	}
	method := http.MethodGet
	var body any
	if enabled != nil {
		method = http.MethodPut
		body = map[string]bool{"enabled": *enabled}
	}
	err := c.do(ctx, method, "/v2/members/"+url.PathEscape(member)+"/incognito", body, &out)
	return out.Enabled, err
}

// Boost gets the current boost state for a local member.
func (s CommerceService) Boost(ctx context.Context, member string) (*BoostState, error) {
	c := s.client
	var out BoostState
	err := c.do(ctx, http.MethodGet, "/v2/members/"+url.PathEscape(member)+"/boost", nil, &out)
	return &out, err
}

// Catalog lists services and prices.
func (s CommerceService) Catalog(ctx context.Context) (*CommerceCatalog, error) {
	c := s.client
	var out CommerceCatalog
	err := c.do(ctx, http.MethodGet, "/v2/commerce/catalog", nil, &out)
	return &out, err
}

// Quote requests a price for a local member and SKU.
func (s CommerceService) Quote(ctx context.Context, member string, sku string, quantity int64) (*CommerceQuote, error) {
	c := s.client
	in := struct {
		Member   string `json:"member"`
		SKU      string `json:"sku"`
		Quantity int64  `json:"quantity"`
	}{member, sku, quantity}
	var out CommerceQuote
	err := c.do(ctx, http.MethodPost, "/v2/commerce/quotes", in, &out)
	return &out, err
}

// Order redeems a quote using the commerce key. Reuse the same external reference on retries.
func (s CommerceService) Order(ctx context.Context, quoteID uuid.UUID, externalOrderRef string) (*CommerceOrder, error) {
	c := s.client
	in := struct {
		QuoteID   uuid.UUID `json:"quote_id"`
		Reference string    `json:"external_order_ref"`
	}{quoteID, externalOrderRef}
	var out CommerceOrder
	err := c.request(ctx, http.MethodPost, "/v2/commerce/orders", in, &out, true)
	return &out, err
}

// Grants lists entitlements for a local member.
func (s CommerceService) Grants(ctx context.Context, member string) ([]CommerceGrant, error) {
	c := s.client
	var out struct {
		Items []CommerceGrant `json:"items"`
	}
	err := c.do(ctx, http.MethodGet, "/v2/members/"+url.PathEscape(member)+"/entitlements", nil, &out)
	return out.Items, err
}

// Balance reports the partner account balance and currency.
type Balance struct {
	Currency string `json:"currency"`
	TestOnly bool   `json:"test_only"`
	Balance  int64  `json:"balance"`
}

// Delivery describes how promoted profiles are delivered.
type Delivery struct {
	Format  string `json:"format"`
	Enabled bool   `json:"enabled"`
	Version int    `json:"version"`
}

// Balance returns the account balance.
func (s CommerceService) Balance(ctx context.Context) (Balance, error) {
	c := s.client
	var out Balance
	err := c.do(ctx, http.MethodGet, "/v2/commerce/balance", nil, &out)
	return out, err
}

// SetDelivery sets the delivery format and whether the partner accepts promoted placements.
func (s CommerceService) SetDelivery(ctx context.Context, format string, enabled bool) (Delivery, error) {
	c := s.client
	var out Delivery
	err := c.do(ctx, http.MethodPut, "/v2/commerce/delivery", map[string]any{"format": format, "enabled": enabled}, &out)
	return out, err
}
