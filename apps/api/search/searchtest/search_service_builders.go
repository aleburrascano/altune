package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	shellhistory "altune/api/search/internal/shell/history"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
)

func NewSearchService(t memory.TB, bg *background.Tracker, providers []ports.SearchProvider, breaker *shell.CircuitBreaker) *shell.SearchService {
	t.Helper()
	return NewSearchServiceConfigured(t, bg, providers, breaker, func(*shell.Collaborators) {}, shell.SearchSettings{})
}

func NewSearchServiceSettings(t memory.TB, bg *background.Tracker, providers []ports.SearchProvider, breaker *shell.CircuitBreaker, settings shell.SearchSettings) *shell.SearchService {
	t.Helper()
	return NewSearchServiceConfigured(t, bg, providers, breaker, func(*shell.Collaborators) {}, settings)
}

func NewSearchServiceWith(t memory.TB, bg *background.Tracker, providers []ports.SearchProvider, breaker *shell.CircuitBreaker, with func(*shell.Collaborators)) *shell.SearchService {
	t.Helper()
	return NewSearchServiceConfigured(t, bg, providers, breaker, with, shell.SearchSettings{})
}

func NewSearchServiceConfigured(t memory.TB, bg *background.Tracker, providers []ports.SearchProvider, breaker *shell.CircuitBreaker, with func(*shell.Collaborators), settings shell.SearchSettings) *shell.SearchService {
	t.Helper()
	collaborators := shell.AbsentCollaborators()
	with(&collaborators)
	if !settings.Votes.Ready() {
		settings.Votes = memory.SyntheticVotes()
	}
	svc, err := shell.NewSearchService(bg, providers, breaker, collaborators, settings)
	if err != nil {
		t.Fatalf("query.NewService: %v", err)
	}
	return svc
}

type artworkParts struct {
	lookup    ports.TaggingArtworkLookup
	cache     ports.ArtworkCache
	mbidIndex ports.MBIDIndex
}

type ArtworkPart func(*artworkParts)

func UseArtworkLookup(l ports.TaggingArtworkLookup) ArtworkPart {
	return func(p *artworkParts) { p.lookup = l }
}

func UseArtworkCache(c ports.ArtworkCache) ArtworkPart {
	return func(p *artworkParts) { p.cache = c }
}

func UseMBIDIndex(i ports.MBIDIndex) ArtworkPart {
	return func(p *artworkParts) { p.mbidIndex = i }
}

func NewArtworkFill(t memory.TB, bg *background.Tracker, parts ...ArtworkPart) *shell.ArtworkFiller {
	t.Helper()
	p := artworkParts{
		lookup:    shell.NoLookup{},
		mbidIndex: shell.NoArtworkMBIDIndex{},
	}
	for _, part := range parts {
		part(&p)
	}
	if p.cache == nil {
		return newPendingFiller(t, bg)
	}
	filler, err := shell.NewArtworkFiller(p.lookup, p.cache, p.mbidIndex, bg)
	if err != nil {
		t.Fatalf("artwork.NewArtworkFiller: %v", err)
	}
	return filler
}

func newPendingFiller(t memory.TB, bg *background.Tracker) *shell.ArtworkFiller {
	t.Helper()
	pending, err := shell.NewPendingFiller(bg)
	if err != nil {
		t.Fatalf("artwork.NewPendingFiller: %v", err)
	}
	return pending
}

func NewHistoryRecorder(t memory.TB, repo ports.HistoryWriter) *shellhistory.Recorder {
	t.Helper()
	svc, err := shellhistory.NewRecorder(repo, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("history.NewRecorder: %v", err)
	}
	return svc
}
