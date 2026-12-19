package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"log/slog"
	"time"
)

const (
	vocabIngestTop     = 5
	vocabIngestTimeout = 3 * time.Second
)

type SpellingHintsIngestor struct {
	vocabStore ports.SpellingHintsStore
	bg         *background.Tracker
}

func NewVocabularyIngestor(vocabStore ports.SpellingHintsStore, bg *background.Tracker) (*SpellingHintsIngestor, error) {
	if vocabStore == nil || bg == nil {
		return nil, core.ErrVocabularyCollaboratorRequired
	}
	return &SpellingHintsIngestor{vocabStore: vocabStore, bg: bg}, nil
}

func (v *SpellingHintsIngestor) Ingest(parentCtx context.Context, results []core.SearchResult) {
	if len(results) == 0 {
		return
	}
	entries := buildVocabEntries(results)

	v.bg.LaunchWithin(parentCtx, "vocab.ingest", vocabIngestTimeout, func(ctx context.Context) {
		for _, e := range entries {
			if err := v.vocabStore.Add(ctx, e); err != nil {
				slog.WarnContext(ctx, "search.v2.vocab_ingest_failed",
					"kind", e.Kind, logging.SearchTextAttr(e.Term), logging.KeyError, logging.ScrubSearchErr(err, e.Term))
			}
		}
	})
}

var vocabKindByResultKind = map[core.ResultKind]core.SpellingHintsKind{
	core.ResultKindArtist: core.VocabKindArtist,
	core.ResultKindTrack:  core.VocabKindTrack,
	core.ResultKindAlbum:  core.VocabKindAlbum,
}

func resultKindToVocabKind(k core.ResultKind) core.SpellingHintsKind {
	if vk, ok := vocabKindByResultKind[k]; ok {
		return vk
	}
	return core.VocabKindQuery
}

func buildVocabEntries(results []core.SearchResult) []core.SpellingHintsEntry {
	limit := min(len(results), vocabIngestTop)
	var entries []core.SpellingHintsEntry
	for _, r := range results[:limit] {
		entries = append(entries, resultVocabEntries(r)...)
	}
	return entries
}

func resultVocabEntries(r core.SearchResult) []core.SpellingHintsEntry {
	text := r.Title
	if r.Subtitle != "" {
		text = r.Title + " - " + r.Subtitle
	}
	entries := []core.SpellingHintsEntry{newVocabEntry(text, resultKindToVocabKind(r.Kind), r.Popularity)}
	if r.Subtitle != "" && r.Kind == core.ResultKindTrack {
		entries = append(entries, newVocabEntry(r.Subtitle, core.VocabKindArtist, r.Popularity))
	}
	return entries
}

func newVocabEntry(term string, kind core.SpellingHintsKind, popularity float64) core.SpellingHintsEntry {
	return core.SpellingHintsEntry{
		Term:       term,
		TermNorm:   music.NormalizeForMatch(term),
		Kind:       kind,
		Popularity: int64(popularity),
	}
}
