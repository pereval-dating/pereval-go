package pereval

import (
	"context"
	"errors"
	"testing"
)

func TestPartnerError(t *testing.T) {
	c := fixture(t, "GET", "/v1/capabilities", 429, `{"error":"limited","message":"Please retry later"}`, nil)
	_, err := c.Capabilities.Get(context.Background())
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Status != 429 || apiErr.Code != "limited" || apiErr.Msg != "Please retry later" {
		t.Fatal(err)
	}
}
