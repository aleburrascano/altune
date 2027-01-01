package wikidata

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

var _ ports.GeniusPages = (*Pages)(nil)

var (
	ErrClientRequired    = errors.New("wikidata pages: an HTTP client is required")
	ErrUserAgentRequired = errors.New("wikidata pages: a user agent is required")
)

const (
	claimsURL         = "https://www.wikidata.org/w/api.php"
	geniusArtistClaim = "P2373"
)

type Pages struct {
	client    *http.Client
	userAgent string
}

func NewPages(client *http.Client, userAgent string) (*Pages, error) {
	switch {
	case client == nil:
		return nil, ErrClientRequired
	case userAgent == "":
		return nil, ErrUserAgentRequired
	}
	return &Pages{client: client, userAgent: userAgent}, nil
}

type claimsAnswer struct {
	Claims map[string][]struct {
		Mainsnak struct {
			Datavalue struct {
				Value json.RawMessage `json:"value"`
			} `json:"datavalue"`
		} `json:"mainsnak"`
	} `json:"claims"`
}

func (p *Pages) GeniusPageOf(ctx context.Context, item store.WikidataID) (store.GeniusPage, error) {
	query := url.Values{"action": {"wbgetclaims"}, "format": {"json"}, "property": {geniusArtistClaim}, "entity": {string(item)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, claimsURL+"?"+query.Encode(), http.NoBody)
	if err != nil {
		return "", fmt.Errorf("wikidata claims: %w", err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	answer, err := providers.FillCall(p.client, req)
	if err != nil {
		return "", fmt.Errorf("wikidata claims: %w", err)
	}
	if answer.Status == http.StatusNotFound {
		return "", nil
	}
	var found claimsAnswer
	if err := json.Unmarshal(answer.Body, &found); err != nil {
		return "", fmt.Errorf("decode wikidata claims: %w", err)
	}
	for _, claim := range found.Claims[geniusArtistClaim] {
		var value string
		if json.Unmarshal(claim.Mainsnak.Datavalue.Value, &value) != nil {
			continue
		}
		if page := store.GeniusPage(value); page.Valid() {
			return page, nil
		}
	}
	return "", nil
}
