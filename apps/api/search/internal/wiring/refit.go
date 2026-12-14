package wiring

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/learning"
	"altune/api/shared/clock"
	"errors"
	"fmt"
)

var errRefitUnavailable = errors.New("model refit needs a database, a model registry and DISCOVERY_REFIT_MAX_TAPS")

func newRefitter(w wiring) (*learning.Refitter, error) {
	if w.registry == nil || w.stores.Pool == nil || w.deps.Search.RefitMaxTaps <= 0 {
		return nil, errRefitUnavailable
	}
	matcherDoc, err := EmbeddedMatcherDocument()
	if err != nil {
		return nil, err
	}
	matcher, err := EmbeddedMatcher()
	if err != nil {
		return nil, err
	}
	votesDoc, err := EmbeddedVotesDocument()
	if err != nil {
		return nil, err
	}
	votes, err := EmbeddedVotes()
	if err != nil {
		return nil, err
	}
	facts := persistence.NewPostgresFactsRepository(w.stores.Pool, clock.Now)
	s := w.deps.Search
	refitter, err := learning.NewRefitter(learning.RefitDeps{
		Taps:       w.stores.Events,
		Facts:      facts,
		Recordings: facts,
		Registry:   w.registry,
		Providers:  w.table.searchProviders(),
		Lane:       BackgroundLane{},
		Embedded: learning.RefitEmbedded{
			Matcher: learning.MatcherLive{Document: matcherDoc, Matcher: matcher},
			Votes:   learning.VotesLive{Document: votesDoc, Votes: votes, Matcher: matcher},
		},
		Sleep:  clock.Sleep,
		Logger: w.deps.Logger,
		Settings: learning.RefitSettings{
			MaxTaps:      s.RefitMaxTaps,
			BusyPause:    s.RefitBusyPause,
			BusyAttempts: s.RefitBusyAttempts,
			CallTimeout:  w.deps.ProviderTimeout,
		},
		Matcher: learning.DefaultMatcherOptions(),
		Votes:   learning.DefaultVotesOptions(),
	})
	if err != nil {
		return nil, fmt.Errorf("build the model refit: %w", err)
	}
	return refitter, nil
}
