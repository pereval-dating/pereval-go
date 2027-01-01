package pereval

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestProtocol130Routes(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		method, path, mime, body string
		call                     func(*Client) error
	}{
		{"GET", "/v2/integration", "", "{}", func(c *Client) error { _, err := c.Integration.Get(ctx); return err }},
		{"PATCH", "/v2/integration", "", "{}", func(c *Client) error {
			_, err := c.Integration.Update(ctx, IntegrationUpdate{Capabilities: map[string]bool{"chat.photos.receive": true}})
			return err
		}},
		{"GET", "/v2/matches/m/capabilities?as=me", "", "{}", func(c *Client) error { _, err := c.Matches.Capabilities(ctx, "m", "me"); return err }},
		{"POST", "/v2/matches/m/photos", "", "{}", func(c *Client) error {
			_, err := c.Messages.SendPhoto(ctx, "m", PhotoMessageRequest{JPEG: []byte("test"), ReplyTo: "reply"})
			return err
		}},
		{"POST", "/v2/matches/m/voice", "", "{}", func(c *Client) error { _, err := c.Messages.SendVoice(ctx, "m", VoiceMessageRequest{}); return err }},
		{"POST", "/v2/matches/m/video-note", "", "{}", func(c *Client) error { _, err := c.Messages.SendVideoNote(ctx, "m", VideoNoteRequest{}); return err }},
		{"PUT", "/v2/matches/m/messages/msg/like", "", "", func(c *Client) error { return c.Messages.SetLike(ctx, "m", "msg", "me", false) }},
		{"GET", "/v2/matches/m/messages/msg/photo?as=me", "image/jpeg", "asset", func(c *Client) error {
			_, err := c.Messages.GetPhoto(ctx, "m", "msg", "me")
			return err
		}},
		{"GET", "/v2/matches/m/messages/msg/voice?as=me", "audio/mp4", "asset", func(c *Client) error {
			_, err := c.Messages.GetVoice(ctx, "m", "msg", "me", "bytes=0-4")
			return err
		}},
		{"GET", "/v2/matches/m/messages/msg/video-note?as=me", "video/mp4", "asset", func(c *Client) error {
			_, err := c.Messages.GetVideoNote(ctx, "m", "msg", "me", "")
			return err
		}},
		{"GET", "/v2/media/video/asset", "video/mp4", "asset", func(c *Client) error { _, err := c.Media.GetVideo(ctx, "asset", ""); return err }},
		{"HEAD", "/v2/media/video/asset", "video/mp4", "", func(c *Client) error { _, err := c.Media.HeadVideo(ctx, "asset", ""); return err }},
		{"POST", "/mcp/demo", "", `{"jsonrpc":"2.0","id":1,"result":{}}`, func(c *Client) error { return c.MCP.Demo(ctx, "tools/list", nil, nil) }},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			c := NewClient(Config{BaseURL: "https://example.test", APIKey: "sandbox", MCPKey: "test-mcp"})
			calls := 0
			c.HTTP = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				calls++
				t.Logf("route %s %s", r.Method, r.URL.EscapedPath())
				if r.Method != tt.method || r.URL.RequestURI() != tt.path {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL)
				}
				auth := "Bearer sandbox"
				if strings.HasPrefix(tt.path, "/v2/media/video/") || tt.path == "/mcp/demo" {
					auth = ""
				}
				if r.Header.Get("Authorization") != auth {
					t.Fatal("wrong API authentication")
				}
				status := http.StatusOK
				switch {
				case strings.HasSuffix(tt.path, "/like"):
					var body map[string]any
					if json.NewDecoder(r.Body).Decode(&body) != nil || body["as"] != "me" || body["liked"] != false {
						t.Fatal("remove reaction missing false value or viewer")
					}
					status = http.StatusNoContent
				case strings.Contains(tt.path, "/voice?"):
					if r.Header.Get("Range") != "bytes=0-4" {
						t.Fatal("missing range")
					}
					status = http.StatusPartialContent
				case strings.HasSuffix(tt.path, "/photos"):
					var body map[string]any
					if json.NewDecoder(r.Body).Decode(&body) != nil || body["photo_jpeg"] != "dGVzdA==" || body["reply_to"] != "reply" {
						t.Fatal("wrong photo encoding or reply")
					}
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {tt.mime}}, Body: io.NopCloser(strings.NewReader(tt.body)), Request: r}, nil
			})}
			if err := tt.call(c); err != nil || calls != 1 {
				t.Fatalf("calls=%d, error=%v", calls, err)
			}
		})
	}
}
