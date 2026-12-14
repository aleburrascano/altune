package discographyreplay

import (
	"altune/api/search"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"time"
)

const (
	artistSearchLimit   = 20
	artistSearchTimeout = 20 * time.Second
)

type Searcher interface {
	Execute(ctx context.Context, userId ids.UserId, query *search.SearchQuery) (*search.SearchOutput, error)
}

func discoverKnownIDs(ctx context.Context, lister Lister, searcher Searcher, s seed) (map[string]string, error) {
	name, err := lister.ArtistName(ctx, s.provider, s.id)
	if err != nil {
		return nil, fmt.Errorf("look up the artist name: %w", err)
	}
	query, err := search.NewSearchQuery(name, search.ResultKindSet{search.ResultKindArtist: true}, artistSearchLimit)
	if err != nil {
		return nil, fmt.Errorf("build the artist search: %w", err)
	}
	searchCtx, cancel := context.WithTimeout(ctx, artistSearchTimeout)
	defer cancel()
	output, err := searcher.Execute(searchCtx, ids.SystemUserId(), query)
	if err != nil {
		return nil, fmt.Errorf("search the artist: %w", err)
	}
	for _, r := range output.Results {
		if r.Kind == search.ResultKindArtist && carries(r, s.provider, s.id) {
			return otherSources(r, s.provider), nil
		}
	}
	return nil, fmt.Errorf("no artist result carries %s:%s", s.provider, s.id)
}

func carries(r search.SearchResult, provider, id string) bool {
	for _, link := range r.Sources {
		if string(link.Provider) == provider && string(link.ExternalID) == id {
			return true
		}
	}
	return false
}

func otherSources(r search.SearchResult, seedProvider string) map[string]string {
	known := map[string]string{}
	for _, link := range r.Sources {
		name := string(link.Provider)
		if name == seedProvider || link.ExternalID == "" {
			continue
		}
		if _, taken := known[name]; !taken {
			known[name] = string(link.ExternalID)
		}
	}
	return known
}
