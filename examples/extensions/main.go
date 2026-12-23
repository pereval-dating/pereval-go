// Demonstrate shared pools, middleware and logging without sending a request.
package main

import (
	"github.com/pereval-dating/pereval-go/v2"
	"log/slog"
	"net/http"
	"time"
)

func identify(next http.RoundTripper) http.RoundTripper {
	return pereval.RoundTripFunc(func(req *http.Request) (*http.Response, error) {
		copy := req.Clone(req.Context())
		copy.Header.Set("X-Client-Name", "example")
		return next.RoundTrip(copy)
	})
}

func main() {
	shared := &http.Client{Timeout: 15 * time.Second}
	defer shared.CloseIdleConnections()
	client, err := pereval.New("https://api.pereval.dating", "example")
	if err != nil {
		panic(err)
	}
	client.HTTP = pereval.WrapHTTP(shared, pereval.SlogLogger(slog.Default()), identify)
}
