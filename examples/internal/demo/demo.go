// Package demo supplies offline responses for the examples.
package demo

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/pereval-dating/pereval-go/v2"
)

// Client returns a client that never connects to the network.
func Client() *pereval.Client {
	return pereval.NewClient(pereval.Config{BaseURL: "https://example.invalid", APIKey: "demo", HTTP: &http.Client{Transport: transport{}}})
}

type transport struct{}

func (transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer r.Body.Close()
	}
	var body string
	switch r.Method + " " + r.URL.RequestURI() {
	case "GET /v2/capabilities":
		body = `{"mode":"sandbox","protocol_version":"1.0.1"}`
	case "POST /v2/likes":
		body = `{"matched":true,"match_id":"match-1"}`
	case "POST /v2/matches/match-1/messages":
		body = `{"id":"message-1","text":"Hello!"}`
	case "GET /v2/events?after=0&limit=100":
		body = `{"items":[{"id":"event-1","seq":1,"type":"match.created","created_at":"2026-01-01T00:00:00Z","data":{}}],"next_after":1}`
	case "GET /v2/events?after=1&limit=100":
		body = `{"items":[],"next_after":1}`
	default:
		return nil, fmt.Errorf("no example response for %s %s", r.Method, r.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Content-Type": {"application/json"}}, Request: r}, nil
}
