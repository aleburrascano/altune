package wikidata

import (
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"net/http"
)

var _ ports.GeniusPages = (*Pages)(nil)

var ErrClientRequired = errors.New("wikidata pages: an HTTP client is required")

type Pages struct {
	client *http.Client
}

func NewPages(client *http.Client) (*Pages, error) {
	return &Pages{client: client}, nil
}

func (p *Pages) GeniusPageOf(ctx context.Context, item store.WikidataID) (store.GeniusPage, error) {
	return "", nil
}
