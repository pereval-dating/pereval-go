package pereval

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

func TestWebhook(t *testing.T) {
	c := NewClient(Config{WebhookSecret: "fixture"})
	body := []byte(`{"id":"evt_a","type":"ping","created_at":"2026-12-01T01:02:03Z","data":{}}`)
	sign := func(b []byte) string {
		m := hmac.New(sha256.New, []byte(c.WebhookSecret))
		m.Write(b)
		return "sha256=" + hex.EncodeToString(m.Sum(nil))
	}
	sig := sign(body)
	e, err := c.Webhooks.Parse(body, sig)
	if err != nil || e.Type != "ping" {
		t.Fatal(e, err)
	}
	if _, err = c.Webhooks.Parse(append(body, ' '), sig); !errors.Is(err, ErrSignature) {
		t.Fatal(err)
	}
	if _, err = c.Webhooks.Parse([]byte("{}"), sign([]byte("{}"))); err == nil {
		t.Fatal("empty envelope")
	}
	c.WebhookSecret = ""
	if c.Webhooks.Verify(body, sign(body)) {
		t.Fatal("missing secret")
	}
}
