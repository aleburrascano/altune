package memory

import (
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
)

func NewDeezerEnrichment(t TB, enricher ports.DeezerEnricher, cache ports.DeezerEnrichmentCache) *shell.DeezerEnrichmentService {
	t.Helper()
	svc, err := shell.NewDeezerEnrichmentService(enricher, cache)
	if err != nil {
		t.Fatalf("details.NewDeezerEnrichmentService: %v", err)
	}
	return svc
}

func NewLyrics(t TB, provider ports.LyricsProvider, cache ports.LyricsCache) *shell.LyricsService {
	t.Helper()
	svc, err := shell.NewLyricsService(provider, cache)
	if err != nil {
		t.Fatalf("details.NewLyricsService: %v", err)
	}
	return svc
}
