package wiring

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/service"
	"altune/api/shared/clock"
	"errors"
	"fmt"
)

var errRefitUnavailable = errors.New("model refit needs a database and a model registry")

var errCaptureUnavailable = errors.New("training capture needs a database and a provider timeout")

func newRefitter(w wiring) (*learning.Refitter, error) {
	registry := modelRegistryOf(w.deps)
	if registry == nil || w.stores.Pool == nil {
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
	refitter, err := learning.NewRefitter(learning.RefitDeps{
		Training:   persistence.NewPostgresTrainingStore(w.stores.Pool),
		Recordings: facts,
		Registry:   registry,
		Accept:     acceptance{live: w.table.liveSearchProviders()},
		Embedded: learning.RefitEmbedded{
			Matcher: learning.MatcherLive{Document: matcherDoc, Matcher: matcher},
			Votes:   learning.VotesLive{Document: votesDoc, Votes: votes, Matcher: matcher},
		},
		Logger:  w.deps.Logger,
		Matcher: learning.DefaultMatcherOptions(),
		Votes:   learning.DefaultVotesOptions(),
	})
	if err != nil {
		return nil, fmt.Errorf("build the model refit: %w", err)
	}
	return refitter, nil
}

func newCollector(w wiring, artist *service.GetArtistContentService) (*learning.Collector, error) {
	if w.deps.Replay || w.stores.Pool == nil || w.deps.ProviderTimeout <= 0 {
		return nil, errCaptureUnavailable
	}
	collector, err := learning.NewCollector(learning.CaptureDeps{
		Taps:        w.stores.Events,
		Training:    persistence.NewPostgresTrainingStore(w.stores.Pool),
		Facts:       persistence.NewPostgresFactsRepository(w.stores.Pool, clock.Now),
		Providers:   w.table.searchProviders(),
		Lister:      artistListings{artist: artist},
		Lane:        PatientLane{},
		Logger:      w.deps.Logger,
		CallTimeout: w.deps.ProviderTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("build the training capture: %w", err)
	}
	return collector, nil
}
