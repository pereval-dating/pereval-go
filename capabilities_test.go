package pereval

import (
	"context"
	"testing"
)

func TestCapabilities(t *testing.T) {
	for _, mode := range []string{"sandbox", "live", "", "other"} {
		t.Run(mode, func(t *testing.T) {
			c := fixture(t, "GET", "/v2/capabilities", 200, `{"protocol_version":"1.0.1","mode":"`+mode+`","commerce_pilot":true}`, nil)
			caps, err := c.Capabilities.Get(context.Background())
			if mode == "sandbox" || mode == "live" {
				if err != nil || caps.Mode != mode || !caps.CommercePilot || caps.ProtocolVersion != "1.0.1" {
					t.Fatal(caps, err)
				}
			} else if err == nil {
				t.Fatal("invalid mode accepted")
			}
		})
	}
}
