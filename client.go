// Package pereval implements the Pereval network partner API.
package pereval

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config holds trusted application settings. Use New for public HTTPS endpoints.
type Config struct {
	BaseURL       string
	APIKey        string
	MCPKey        string // Dedicated partner MCP credential. Never used for REST.
	CommerceKey   string
	WebhookSecret string
	HTTP          *http.Client
}

// Client shares its configuration across services. Construct it with New or
// NewClient. Do not copy it or change settings while requests are in flight.
type Client struct {
	Config
	Attributes   AttributesService
	Actions      ActionsService
	Audience     AudienceService
	Reactions    ReactionsService
	Exchange     ExchangeService
	Members      MembersService
	Feed         FeedService
	Likes        LikesService
	Matches      MatchesService
	Messages     MessagesService
	Events       EventsService
	Webhooks     WebhooksService
	Photos       PhotosService
	Moderation   ModerationService
	Commerce     CommerceService
	Health       HealthService
	Languages    LanguagesService
	MCP          MCPService
	Capabilities CapabilitiesService
	Integration  IntegrationService
	Media        MediaService
}

// NewClient supports prevalidated settings, including private HTTP endpoints
// and disabled integrations. Call Enabled before using an optional integration.
func NewClient(cfg Config) *Client {
	c := &Client{Config: cfg}
	c.Attributes = AttributesService{client: c}
	c.Actions = ActionsService{client: c}
	c.Audience = AudienceService{client: c}
	c.Reactions = ReactionsService{client: c}
	c.Exchange = ExchangeService{client: c}
	c.Members = MembersService{client: c}
	c.Feed = FeedService{client: c}
	c.Likes = LikesService{client: c}
	c.Matches = MatchesService{client: c}
	c.Messages = MessagesService{client: c}
	c.Events = EventsService{client: c}
	c.Webhooks = WebhooksService{client: c}
	c.Photos = PhotosService{client: c}
	c.Moderation = ModerationService{client: c}
	c.Commerce = CommerceService{client: c}
	c.Health = HealthService{client: c}
	c.Languages = LanguagesService{client: c}
	c.MCP = MCPService{client: c}
	c.Capabilities = CapabilitiesService{client: c}
	c.Integration = IntegrationService{client: c}
	c.Media = MediaService{client: c}
	return c
}

// New validates an HTTPS endpoint and partner key before constructing a client.
func New(baseURL, apiKey string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("pereval: expected an HTTPS base URL and API key")
	}
	return NewClient(Config{BaseURL: strings.TrimRight(baseURL, "/"), APIKey: apiKey}), nil
}

// Enabled reports whether an endpoint and REST key are configured.
func (c *Client) Enabled() bool {
	return c != nil && c.BaseURL != "" && c.APIKey != ""
}

func (c *Client) authorize(req *http.Request, path string) error {
	if path == "/healthz" || path == "/readyz" || path == "/mcp/demo" || strings.HasPrefix(path, "/v2/media/video/") {
		return nil
	}
	key := c.APIKey
	if path == "/mcp" {
		key = c.MCPKey
		if strings.TrimSpace(key) == "" {
			return errors.New("pereval: missing MCP key")
		}
	} else if strings.TrimSpace(key) == "" {
		return errors.New("pereval: missing API key")
	}
	req.Header.Set("Authorization", "Bearer "+key)
	return nil
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	return c.request(ctx, method, path, body, out, false)
}

func (c *Client) request(ctx context.Context, method, path string, body, out any, spending bool, extra ...http.Header) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rd)
	if err != nil {
		return err
	}
	if err := c.authorize(req, path); err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for _, headers := range extra {
		for name, values := range headers {
			req.Header[name] = values
		}
	}

	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	if spending {
		req.Header.Set("X-Commerce-Key", c.CommerceKey)
	}
	client := *hc
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	hc = &client
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		e := &Error{Status: resp.StatusCode}
		_ = json.Unmarshal(raw, e)

		return e
	}
	if (path == "/v2/commerce/superlikes" || path == "/v2/commerce/superlikes/resolve") && resp.StatusCode != http.StatusOK {
		return errors.New("pereval: expected HTTP 200 for a superlike receipt")
	}
	if str, ok := out.(*string); ok {
		*str = string(raw)
		return nil
	}
	if resp.StatusCode == http.StatusNoContent {
		if info, ok := out.(*deletionHeaders); ok {
			info.id = resp.Header.Get("X-Deletion-ID")
			info.ignored = resp.Header.Get("X-Deletion-Ignored") == "true"
		}
		return nil
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}

	return nil
}

func items[T any](ctx context.Context, c *Client, method, path string, body any, extra ...http.Header) ([]T, error) {
	var out struct {
		Items []T `json:"items"`
	}
	if err := c.request(ctx, method, path, body, &out, false, extra...); err != nil {
		return nil, err
	}
	return out.Items, nil
}
