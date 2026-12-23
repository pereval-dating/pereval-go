package pereval

import (
	"context"
	"testing"
)

func TestLanguagesList(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v2/languages", 200, `{"translated":["en","de"]}`, nil)
	if langs, err := c.Languages.List(ctx); err != nil || len(langs) != 2 {
		t.Fatal(langs, err)
	}
}
