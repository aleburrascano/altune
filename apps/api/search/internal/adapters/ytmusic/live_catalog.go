package ytmusic

import (
	"altune/api/search/internal/core/find"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"context"
	"net/http"
)

type LiveCatalog struct{}

func NewLiveCatalog(transport http.RoundTripper, sleep clock.Sleeper, jitter random.Unit) (*LiveCatalog, error) {
	return &LiveCatalog{}, nil
}

func (c *LiveCatalog) Search(ctx context.Context, query find.Query) (find.Answer, error) {
	return find.Answer{}, nil
}
