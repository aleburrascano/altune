package searchtest

import (
	"altune/go-api/internal/search/internal/adapters/handler"
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/search/internal/service"
	"altune/go-api/internal/shared/clock"
)

func CompleteServices(t memory.TB, given handler.DiscoveryServices) handler.DiscoveryServices {
	t.Helper()
	s := withNoOpStandIns(withFakeBackedServices(t, given))
	s.RateLimits = withDefaultLimits(s.RateLimits)
	return s
}

func withFakeBackedServices(t memory.TB, given handler.DiscoveryServices) handler.DiscoveryServices {
	t.Helper()
	s := given
	if s.Search == nil {
		s.Search = NewSearchService(t, memory.NewTracker(t), nil, service.NewCircuitBreaker(clock.Now))
	}
	if s.History == nil {
		s.History = memory.NewListHistory(t, &memory.FakeHistoryReader{})
	}
	if s.RecordHistory == nil {
		s.RecordHistory = NewHistoryRecorder(t, &memory.FakeHistoryWriter{})
	}
	if s.ClearHistory == nil {
		s.ClearHistory = memory.NewClearHistory(t, &memory.FakeHistoryEraser{})
	}
	if s.Album == nil {
		s.Album = NewAlbumTracks(t, map[domain.ProviderName]ports.AlbumContentProvider{})
	}
	if s.Artist == nil {
		s.Artist = NewArtistContent(t, map[domain.ProviderName]ports.ArtistContentProvider{})
	}
	if s.Related == nil {
		s.Related = memory.NewRelatedTracks(t, map[string]ports.RelatedTracksProvider{})
	}
	if s.Suggest == nil {
		s.Suggest = service.NewSuggestService(&memory.FakeVocabularyStore{})
	}
	if s.Event == nil {
		s.Event = memory.NewRecordEvent(t, &memory.FakeEventStore{})
	}
	if s.Favorites == nil {
		s.Favorites = memory.NewFavorites(t, &memory.FakeFavoritesRepo{})
	}
	if s.Enrichers.Deezer == nil {
		s.Enrichers.Deezer = memory.NewDeezerEnrichment(t, &memory.DeezerEnricher{}, memory.NewNameKeyedCache[domain.DeezerEnrichment]())
	}
	if s.Enrichers.Lyrics == nil {
		s.Enrichers.Lyrics = memory.NewLyrics(t, &memory.LyricsProvider{}, memory.NewNameKeyedCache[domain.DeezerLyrics]())
	}
	return s
}

func withNoOpStandIns(given handler.DiscoveryServices) handler.DiscoveryServices {
	s := given
	if s.Enrich == nil {
		s.Enrich = handler.UnconfiguredEnrichment{}
	}
	if s.Unreleased == nil {
		s.Unreleased = handler.NoUnreleased{}
	}
	if s.Ownership == nil {
		s.Ownership = handler.NoOwnership{}
	}
	if s.ClientEvents == nil {
		s.ClientEvents = handler.NoClientEvents{}
	}
	return s
}

func withDefaultLimits(given handler.DiscoveryRateLimits) handler.DiscoveryRateLimits {
	defaults := handler.DefaultDiscoveryRateLimits
	for _, pair := range []struct{ got, def *handler.RequestLimit }{
		{&given.Search, &defaults.Search},
		{&given.Suggest, &defaults.Suggest},
		{&given.Events, &defaults.Events},
		{&given.Content, &defaults.Content},
		{&given.Favorites, &defaults.Favorites},
		{&given.History, &defaults.History},
	} {
		if *pair.got == (handler.RequestLimit{}) {
			*pair.got = *pair.def
		}
	}
	return given
}
