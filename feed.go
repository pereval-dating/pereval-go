package pereval

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// FeedService fetches candidate profiles for a member.
type FeedService struct{ client *Client }

// Video pairs a video with its cover image.
type Video struct {
	URL    string `json:"url"`
	Poster string `json:"poster"`
}

// Profile is a network profile as seen by the requesting member.
type Profile struct {
	PhotoPaths           []string `json:"photo_paths,omitempty"`
	AvatarPath           string   `json:"avatar_path,omitempty"`
	VerifiedPhotoIndexes []int    `json:"verified_photo_indexes,omitempty"`
	LikedYou             bool     `json:"liked_you,omitempty"`

	VerifiedBy      string     `json:"verified_by,omitempty"`
	Promotion       *Promotion `json:"promotion,omitempty"`
	NetworkID       string     `json:"network_id"`
	Partner         Partner    `json:"partner"`
	DisplayName     string     `json:"display_name"`
	Age             int        `json:"age"`
	Gender          string     `json:"gender"`
	City            string     `json:"city"`
	Country         string     `json:"country,omitempty"`
	DistanceKM      *int       `json:"distance_km,omitempty"`
	Languages       []string   `json:"languages"`
	Bio             string     `json:"bio"`
	BioOriginal     string     `json:"bio_original,omitempty"`
	BioTranslated   bool       `json:"bio_translated"`
	Photos          []string   `json:"photos"`
	Videos          []Video    `json:"videos,omitempty"`
	PhotoVerified   bool       `json:"photo_verified"`
	Intents         []string   `json:"intents"`
	ArrangementRole string     `json:"-"` // Deprecated: ignored by the network.
	HeightCM        *int       `json:"height_cm,omitempty"`

	SuperLike *SuperLike `json:"super_like,omitempty"`
}

// Partner identifies the platform that owns a profile.
type Partner struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// FeedParams selects nearby or world profiles. Supply both coordinates or neither.
type FeedParams struct {
	AgeMin, AgeMax           int
	Intent, Language, Gender string
	Limit                    int
	Scope                    string
	RadiusKM                 int
	// Deprecated: height does not affect discovery. Ignored.
	HeightMin, HeightMax int
	VerifiedOnly         bool
	Background           bool
	Lat, Lon             *float64
	City, Country        string
	Cursor, RequestRef   string
}

// FeedPage contains profiles, the remaining allowance and the next page cursor.
type FeedPage struct {
	RefreshCursor  string    `json:"refresh_cursor,omitempty"`
	Restarted      bool      `json:"restarted,omitempty"`
	RemainingToday int       `json:"remaining_today,omitempty"`
	Items          []Profile `json:"items"`
	NextCursor     string    `json:"next_cursor"`
}

// List returns a page of profiles for a local external ID.
func (s FeedService) List(ctx context.Context, externalID string, f FeedParams) (FeedPage, error) {
	c := s.client
	var out FeedPage
	q := url.Values{"limit": {strconv.Itoa(f.Limit)}, "scope": {f.Scope}}
	for k, v := range map[string]int{"age_min": f.AgeMin, "age_max": f.AgeMax, "radius_km": f.RadiusKM} {
		if v > 0 {
			q.Set(k, strconv.Itoa(v))
		}
	}
	for k, v := range map[string]string{"intent": f.Intent, "language": f.Language, "gender": f.Gender} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if f.Background {
		q.Set("background", "true")
	}
	if f.VerifiedOnly {
		q.Set("verified_only", "true")
	}
	if f.Lat != nil && f.Lon != nil {
		q.Set("lat", strconv.FormatFloat(*f.Lat, 'f', 4, 64))
		q.Set("lon", strconv.FormatFloat(*f.Lon, 'f', 4, 64))
	}
	if f.City != "" {
		q.Set("city", f.City)
	}
	if f.Country != "" {
		q.Set("country", f.Country)
	}
	if f.Cursor != "" {
		q.Set("cursor", f.Cursor)
	}
	path := "/v2/members/" + url.PathEscape(externalID) + "/feed?" + q.Encode()
	headers := make(http.Header)
	if f.RequestRef != "" {
		headers.Set("X-Feed-Request-Ref", f.RequestRef)
	}
	err := c.request(ctx, http.MethodGet, path, nil, &out, false, headers)
	return out, err
}

// Promotion identifies a promoted placement in a feed.
type Promotion struct {
	Generation string `json:"generation"`
	Kind       string `json:"kind"`
}
