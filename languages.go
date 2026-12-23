package pereval

import (
	"context"
	"net/http"
)

// LanguagesService lists supported languages.
type LanguagesService struct{ client *Client }

// List returns language codes supported for translation.
func (s LanguagesService) List(ctx context.Context) ([]string, error) {
	c := s.client
	var out struct {
		Translated []string `json:"translated"`
	}
	err := c.do(ctx, http.MethodGet, "/v2/languages", nil, &out)
	return out.Translated, err
}
