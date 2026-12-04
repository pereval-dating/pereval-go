package pereval

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
)

// WebhooksService authenticates and decodes incoming events.
type WebhooksService struct{ client *Client }

// Verify checks X-Network-Signature against the original, unmodified request body.
func (s WebhooksService) Verify(body []byte, signature string) bool {
	c := s.client
	if c == nil || c.WebhookSecret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(c.WebhookSecret))
	mac.Write(body)

	return hmac.Equal([]byte(signature), []byte("sha256="+hex.EncodeToString(mac.Sum(nil))))
}

// ErrSignature indicates a missing secret or an invalid webhook signature.
var ErrSignature = errors.New("pereval: invalid webhook signature")

// Parse verifies the signature before decoding and validating the event envelope.
func (s WebhooksService) Parse(body []byte, signature string) (*Event, error) {
	if !s.Verify(body, signature) {
		return nil, ErrSignature
	}
	var e Event
	if err := json.Unmarshal(body, &e); err != nil {
		return nil, err
	}
	if e.ID == "" || e.Type == "" || e.CreatedAt.IsZero() || len(e.Data) == 0 || e.Data[0] != '{' {
		return nil, errors.New("pereval: incomplete event")
	}
	return &e, nil
}
