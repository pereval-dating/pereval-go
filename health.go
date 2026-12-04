package pereval

import (
	"context"
	"fmt"
	"net/http"
)

// HealthService checks service liveness and readiness.
type HealthService struct{ client *Client }

// Live checks process liveness without sending credentials.
func (s HealthService) Live(ctx context.Context) error {
	c := s.client
	return c.probe(ctx, "/healthz")
}

// Ready checks database readiness without sending credentials.
func (s HealthService) Ready(ctx context.Context) error {
	c := s.client
	return c.probe(ctx, "/readyz")
}

func (c *Client) probe(ctx context.Context, path string) error {
	var body string
	if err := c.do(ctx, http.MethodGet, path, nil, &body); err != nil {
		return err
	}
	if body != "ok" {
		return fmt.Errorf("pereval: unexpected %s response", path)
	}
	return nil
}
