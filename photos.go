package pereval

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

// PhotosService retrieves photos and manages verification checks.
type PhotosService struct{ client *Client }

// PhotoCheck describes a verification session and its per-photo verdicts.
type PhotoCheck struct {
	CreatedAt    time.Time  `json:"created_at,omitempty"`
	Attempts     int        `json:"attempts,omitempty"`
	ID           string     `json:"id"`
	Ref          string     `json:"ref"`
	URL          string     `json:"url"`
	Status       string     `json:"status"`
	Reason       string     `json:"reason"`
	ExpiresAt    time.Time  `json:"expires_at"`
	CheckedAt    *time.Time `json:"checked_at"`
	DisputeUntil *time.Time `json:"dispute_until"`
	DisputedAt   *time.Time `json:"disputed_at"`
	DecidedAt    *time.Time `json:"decided_at"`
	Note         string     `json:"note"`
	Photos       []struct {
		URL                  string `json:"url"`
		ID                   string `json:"id"`
		Verdict              string `json:"verdict"`
		ComparisonsRemaining *int   `json:"comparisons_remaining,omitempty"`
	} `json:"photos"`
}

// CheckPhoto identifies a photo submitted for verification.
type CheckPhoto struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// CreateCheck starts a verification session and returns a URL for the member.
func (s PhotosService) CreateCheck(ctx context.Context, ref, lang, returnURL string, photos []CheckPhoto) (*PhotoCheck, error) {
	c := s.client
	var out PhotoCheck
	err := c.do(ctx, http.MethodPost, "/v2/photo-checks", map[string]any{"ref": ref, "lang": lang, "return_url": returnURL, "photos": photos}, &out)

	return &out, err
}

// GetCheck retrieves a verification session by network check ID.
func (s PhotosService) GetCheck(ctx context.Context, id string) (*PhotoCheck, error) {
	c := s.client
	var out PhotoCheck
	err := c.do(ctx, http.MethodGet, "/v2/photo-checks/"+url.PathEscape(id), nil, &out)
	return &out, err
}

const maxBrowsablePhotoBytes = 15 << 20

// Browse downloads an authenticated profile image and returns its MIME type.
func (s PhotosService) Browse(ctx context.Context, viewer, peer, key string) ([]byte, string, error) {
	return s.BrowseSize(ctx, viewer, peer, key, "")
}

// BrowseSize requests a small, medium or large profile image.
func (s PhotosService) BrowseSize(ctx context.Context, viewer, peer, key, size string) ([]byte, string, error) {
	c := s.client
	path := "/v2/members/" + url.PathEscape(viewer) + "/photos/" + url.PathEscape(peer) + "/" + url.PathEscape(key)
	if size != "" {
		path += "?size=" + url.QueryEscape(size)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return nil, "", err
	}
	if err := c.authorize(req, path); err != nil {
		return nil, "", err
	}
	client := http.Client{Timeout: 10 * time.Second}
	if c.HTTP != nil {
		client = *c.HTTP
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", &Error{Status: resp.StatusCode}
	}
	mime := resp.Header.Get("Content-Type")
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif", "image/svg+xml":
	default:
		return nil, "", &Error{Status: http.StatusBadGateway}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBrowsablePhotoBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxBrowsablePhotoBytes {
		return nil, "", &Error{Status: http.StatusBadGateway}
	}
	return data, mime, nil
}
