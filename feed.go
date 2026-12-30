package pereval

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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
	PhotoPaths []string `json:"photo_paths,omitempty"`
	AvatarPath string   `json:"avatar_path,omitempty"`
	// VerifiedPhotoIndexes are zero-based in the visible photos, excluding videos.
	// A partial selfie match can provide indexes without an overall mark.
	VerifiedPhotoIndexes []int `json:"verified_photo_indexes,omitempty"`
	LikedYou             bool  `json:"liked_you,omitempty"`

	// VerificationSource is "partner" or "pereval" for a current mark.
	// An older API may omit it. VerifiedBy is the legacy partner-only field.
	VerificationSource string     `json:"verification_source,omitempty"`
	VerifiedBy         string     `json:"verified_by,omitempty"`
	Promotion          *Promotion `json:"promotion,omitempty"`
	NetworkID          string     `json:"network_id"`
	Partner            Partner    `json:"partner"`
	DisplayName        string     `json:"display_name"`
	Age                int        `json:"age"`
	Gender             string     `json:"gender"`
	City               string     `json:"city"`
	Country            string     `json:"country,omitempty"`
	DistanceKM         *int       `json:"distance_km,omitempty"`
	Languages          []string   `json:"languages"`
	Bio                string     `json:"bio"`
	BioOriginal        string     `json:"bio_original,omitempty"`
	BioTranslated      bool       `json:"bio_translated"`
	Photos             []string   `json:"photos"`
	Videos             []Video    `json:"videos,omitempty"`
	PhotoVerified      bool       `json:"photo_verified"`
	Intents            []string   `json:"intents"`
	ArrangementRole    string     `json:"-"` // Deprecated: ignored by the network.
	HeightCM           *int       `json:"height_cm,omitempty"`

	Actions   *PairActions `json:"actions,omitempty"`
	SuperLike *SuperLike   `json:"super_like,omitempty"`
}

// Partner identifies the platform that owns a profile.
type Partner struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// FeedParams selects nearby or world profiles. Supply both coordinates or neither.
type FeedParams struct {
	AgeMin, AgeMax int
	// Deprecated: use Attributes.Feed with Conditions. A non-empty value returns ErrIntentRemoved.
	Intent           string
	Language, Gender string
	// Countries restricts world search. Leave nil for all countries.
	Countries []string
	Limit     int
	Scope     string
	RadiusKM  int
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

// ErrIntentRemoved prevents a retired filter from silently broadening a search.
var ErrIntentRemoved = errors.New("pereval: intent was removed, use conditions in Attributes.Feed (attribute-feed)")

// List returns a page of profiles for a local external ID.
func (s FeedService) List(ctx context.Context, externalID string, f FeedParams) (FeedPage, error) {
	c := s.client
	var out FeedPage
	if f.Intent != "" {
		return out, ErrIntentRemoved
	}
	if f.Countries != nil && len(f.Countries) == 0 {
		return out, errors.New("pereval: countries must not be empty")
	}
	q := url.Values{}
	if f.Limit != 0 {
		q.Set("limit", strconv.Itoa(f.Limit))
	}
	// An explicitly empty scope would override the filters stored in a cursor.
	if f.Scope != "" {
		q.Set("scope", f.Scope)
	}
	for k, v := range map[string]int{"age_min": f.AgeMin, "age_max": f.AgeMax, "radius_km": f.RadiusKM} {
		if v > 0 {
			q.Set(k, strconv.Itoa(v))
		}
	}
	for k, v := range map[string]string{"language": f.Language, "gender": f.Gender} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if f.Countries != nil {
		for _, code := range f.Countries {
			if strings.Contains(code, ",") {
				return out, errors.New("pereval: supply one country code per element")
			}
		}
		q.Set("countries", strings.Join(f.Countries, ","))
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
	headers := profileCardHeaders(ctx)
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
