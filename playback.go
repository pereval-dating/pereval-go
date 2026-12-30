package pereval

import (
	"context"
	"net/http"
	"strconv"
)

type playbackKey struct{}

// WithProfileVideoPlayback declares whether this viewer can play profile videos.
// Use the returned context with Feed.List, Attributes.Feed, Likes.List,
// Likes.Page, Likes.IncomingPage or Likes.Incoming. Other operations ignore it.
// Without a declaration playback is unknown. This is aggregate reporting only,
// independent of upload permissions and whether anyone actually watched a clip.
func WithProfileVideoPlayback(ctx context.Context, enabled bool) context.Context {
	return context.WithValue(ctx, playbackKey{}, enabled)
}

func profileCardHeaders(ctx context.Context) http.Header {
	headers := make(http.Header)
	if ctx != nil {
		if enabled, ok := ctx.Value(playbackKey{}).(bool); ok {
			headers.Set("X-Profile-Video-Playback", strconv.FormatBool(enabled))
		}
	}
	return headers
}
