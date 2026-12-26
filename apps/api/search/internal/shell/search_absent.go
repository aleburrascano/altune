package shell

import (
	"altune/api/search/internal/core"
	shellevent "altune/api/search/internal/shell/event"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
)

type NoRelated struct{}

func (NoRelated) Execute(context.Context, ids.UserId, []core.SearchResult) []core.RelatedGroup {
	return nil
}

type NoResultCache struct{}

func (NoResultCache) Get(context.Context, string) ([]core.SearchResult, bool) { return nil, false }

func (NoResultCache) Set(context.Context, string, []core.SearchResult) {}

type NoProviderResultCache struct{}

func (NoProviderResultCache) Get(context.Context, core.Provider, string) ([]core.SearchResult, bool) {
	return nil, false
}

func (NoProviderResultCache) Set(context.Context, core.Provider, string, []core.SearchResult) {
}

type NoEventStore struct{}

func (NoEventStore) Append(context.Context, core.InteractionEvent) error { return nil }

type NoHistoryWriter struct{}

func (NoHistoryWriter) Insert(context.Context, *core.SearchHistoryEntry) error { return nil }

func (NoHistoryWriter) TrimToN(context.Context, ids.UserId, int) error { return nil }

type NoFavorites struct{}

func (NoFavorites) Add(_ context.Context, _ ids.UserId, fav core.Favorite) (core.Favorite, error) {
	return fav, nil
}

func (NoFavorites) Remove(context.Context, ids.UserId, core.ResultKind, string) error {
	return nil
}

func (NoFavorites) ListForUser(context.Context, ids.UserId) ([]core.Favorite, error) {
	return nil, nil
}

type NoSpellingHints struct{}

func (NoSpellingHints) SuggestByPrefix(context.Context, string, int) ([]core.SpellingHintsEntry, error) {
	return nil, nil
}

func (NoSpellingHints) FindClosest(context.Context, string, int) ([]core.SpellingHintsEntry, error) {
	return nil, nil
}

func (NoSpellingHints) Add(context.Context, core.SpellingHintsEntry) error { return nil }

func (NoSpellingHints) BulkAdd(context.Context, []core.SpellingHintsEntry) error { return nil }

func (NoSpellingHints) Trim(context.Context, int) error { return nil }

func AbsentCollaborators() Collaborators {
	return Collaborators{
		Artwork:       NoFill{},
		Related:       NoRelated{},
		History:       NoHistoryWriter{},
		Vocabulary:    NoSpellingHints{},
		Events:        NoEventStore{},
		Activity:      shellevent.NoopActivityFeed{},
		Favorites:     NoFavorites{},
		ResultCache:   NoResultCache{},
		ProviderCache: NoProviderResultCache{},
		HeldSlates:    NoResultCache{},
		Facts:         AbsentFacts(),

		DeadlineTimer: clock.NewTimer,
		Now:           clock.Now,
		IDs:           ids.Real,
	}
}
