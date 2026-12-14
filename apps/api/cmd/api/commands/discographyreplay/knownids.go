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
	listings, _ := lister.ReleaseListings(ctx, s.provider, s.id, nil)
	name := artistName(listings, s.provider)
	if name == "" {
		return nil, fmt.Errorf("the %s listing names no artist", s.provider)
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

func artistName(listings []search.ReleaseListing, provider string) string {
	counts := map[string]int{}
	best := ""
	for _, l := range listings {
		if string(l.Provider) != provider {
			continue
		}
		for _, r := range l.Releases {
			counts[r.Subtitle]++
			if r.Subtitle != "" && counts[r.Subtitle] > counts[best] {
				best = r.Subtitle
			}
		}
	}
	return best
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
