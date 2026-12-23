package pereval

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MediaResponse contains the data and the origin headers, including Content-Range.
type MediaResponse struct {
	Status int
	Header http.Header
	Bytes  []byte
}

// MediaService reads network-approved profile clips and posters.
type MediaService struct{ client *Client }

// GetVideo fetches a clip or poster. An empty byteRange requests the full asset.
func (s MediaService) GetVideo(ctx context.Context, asset, byteRange string) (*MediaResponse, error) {
	return s.client.fetchMedia(ctx, http.MethodGet, "/v2/media/video/"+url.PathEscape(asset), byteRange, "video/mp4|image/jpeg|image/png|image/webp")
}

// HeadVideo reads the headers for a clip or poster without downloading its body.
func (s MediaService) HeadVideo(ctx context.Context, asset, byteRange string) (*MediaResponse, error) {
	return s.client.fetchMedia(ctx, http.MethodHead, "/v2/media/video/"+url.PathEscape(asset), byteRange, "video/mp4|image/jpeg|image/png|image/webp")
}

func (c *Client) fetchMedia(ctx context.Context, method, path, byteRange, allowedTypes string) (*MediaResponse, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(path, "/v2/media/video/") {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	if byteRange != "" {
		req.Header.Set("Range", byteRange)
	}
	client := http.Client{Timeout: 20 * time.Second}
	if c.HTTP != nil {
		client = *c.HTTP
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	const maxAsset = 21 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAsset+1))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		failure := &Error{Status: resp.StatusCode}
		_ = json.Unmarshal(data, failure)
		return nil, failure
	}
	contentType := strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0])
	if !strings.Contains("|"+allowedTypes+"|", "|"+contentType+"|") ||
		len(data) > maxAsset || (method != http.MethodHead && len(data) == 0) {
		return nil, fmt.Errorf("pereval: invalid media response")
	}
	return &MediaResponse{Status: resp.StatusCode, Header: resp.Header.Clone(), Bytes: data}, nil
}
