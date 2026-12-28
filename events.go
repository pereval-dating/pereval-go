package pereval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// EventsService polls for events by sequence number.
type EventsService struct{ client *Client }

// Event is shared by polling and webhooks. Only polling sets Seq. Decode Data according to Type.
type Event struct {
	LocalID string `json:"local_id,omitempty"`

	Seq       int64           `json:"seq,omitempty"`
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	CreatedAt time.Time       `json:"created_at"`
	Data      json.RawMessage `json:"data"`
}

// EventPage holds a batch of events and the next polling cursor.
type EventPage struct {
	Items     []Event `json:"items"`
	NextAfter int64   `json:"next_after"`
}

// List marks returned events delivered. Commit NextAfter only after processing all items. A zero
// limit selects 100.
func (s EventsService) List(ctx context.Context, after int64, limit int) (EventPage, error) {
	c := s.client
	if limit == 0 {
		limit = 100
	}
	if after < 0 || limit < 1 || limit > 500 {
		return EventPage{}, errors.New("pereval: invalid cursor or event limit")
	}
	var page EventPage
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/v2/events?after=%d&limit=%d", after, limit), nil, &page)
	if err != nil {
		return EventPage{}, err
	}
	if page.NextAfter < after || (len(page.Items) > 0 && page.NextAfter <= after) {
		return EventPage{}, errors.New("pereval: invalid next_after")
	}
	return page, nil
}
