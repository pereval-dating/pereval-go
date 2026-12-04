package pereval

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// RoundTripFunc adapts a function to http.RoundTripper.
type RoundTripFunc func(*http.Request) (*http.Response, error)

func (f RoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Middleware wraps the next transport once, in declaration order (outermost first).
// Transports must be safe for concurrent use.
type Middleware func(http.RoundTripper) http.RoundTripper

// LogEntry describes the exchange up to response headers. Status is zero on transport failure.
// The SDK never includes URLs, headers, bodies or raw errors in the entry.
type LogEntry struct {
	Method   string
	Status   int
	Duration time.Duration
	Level    slog.Level
}

// Logger receives HTTP metadata. Implementations must be concurrency-safe.
type Logger interface {
	LogHTTP(context.Context, LogEntry)
}

// LoggerFunc adapts a callback to Logger.
type LoggerFunc func(context.Context, LogEntry)

func (f LoggerFunc) LogHTTP(ctx context.Context, entry LogEntry) { f(ctx, entry) }

// SlogLogger connects a standard structured logger or any compatible slog.Handler.
func SlogLogger(l *slog.Logger) Logger {
	if l == nil {
		return nil
	}
	return LoggerFunc(func(ctx context.Context, e LogEntry) {
		l.Log(ctx, e.Level, "Pereval HTTP", "method", e.Method, "status", e.Status, "duration", e.Duration)
	})
}

func logHTTP(ctx context.Context, l Logger, entry LogEntry) {
	// The caller's logging code must not discard a successful response.
	defer func() { _ = recover() }()
	l.LogHTTP(ctx, entry)
}

// WrapHTTP copies a client, sharing its transport and connection pool. The caller
// owns the pool. A nil client uses http.DefaultTransport and a 20-second timeout.
// Assign the result to Config.HTTP for every service, including photo downloads.
func WrapHTTP(base *http.Client, logger Logger, layers ...Middleware) *http.Client {
	client := http.Client{Timeout: 20 * time.Second}
	if base != nil {
		client = *base
	}
	next := client.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	for i := len(layers) - 1; i >= 0; i-- {
		next = layers[i](next)
	}
	client.Transport = next
	if logger != nil {
		client.Transport = RoundTripFunc(func(req *http.Request) (*http.Response, error) {
			start := time.Now()
			resp, err := next.RoundTrip(req)
			entry := LogEntry{Method: req.Method, Duration: time.Since(start), Level: slog.LevelInfo}
			if resp != nil {
				entry.Status = resp.StatusCode
			}
			switch {
			case err != nil || resp == nil || entry.Status >= 500:
				entry.Level = slog.LevelError
			case entry.Status >= 300:
				entry.Level = slog.LevelWarn
			}
			logHTTP(req.Context(), logger, entry)
			return resp, err
		})
	}
	return &client
}
