package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	vocabIngestTop       = 5
	everyResultOnOnePage = 50
)

type ingestedSearch struct {
	shown   []core.SearchResult
	entries []core.SpellingHintsEntry
}

func searchAndIngest(t *testing.T, query string, kinds map[core.ResultKind]bool, results ...core.SearchResult) ingestedSearch {
	t.Helper()
	bg := memory.NewTracker(t)
	var mu sync.Mutex
	var entries []core.SpellingHintsEntry
	store := &memory.FakeVocabularyStore{AddFn: func(e core.SpellingHintsEntry) error {
		mu.Lock()
		defer mu.Unlock()
		entries = append(entries, e)
		return nil
	}}
	p := &memory.FakeProvider{Provider: core.ProviderDeezer, Results: results}
	svc := searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, shell.NewCircuitBreaker(clock.Now), func(c *shell.Collaborators) { c.Vocabulary = store })
	q, err := core.NewSearchQuery(query, kinds, everyResultOnOnePage)
	if err != nil {
		t.Fatalf("NewSearchQuery: %v", err)
	}
	out, err := svc.Execute(t.Context(), memory.NewUser(), q)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	bg.Wait()
	mu.Lock()
	defer mu.Unlock()
	return ingestedSearch{shown: out.Results, entries: entries}
}

func allKinds() map[core.ResultKind]bool {
	return map[core.ResultKind]bool{
		core.ResultKindArtist: true,
		core.ResultKindTrack:  true,
		core.ResultKindAlbum:  true,
	}
}

func entryFor(t *testing.T, entries []core.SpellingHintsEntry, term string) core.SpellingHintsEntry {
	t.Helper()
	for _, e := range entries {
		if e.Term == term {
			return e
		}
	}
	t.Fatalf("no vocabulary entry for %q in %+v", term, entries)
	return core.SpellingHintsEntry{}
}

func TestSearchIngest_MapsEachShownResultToVocabularyEntries(t *testing.T) {
	got := searchAndIngest(t, "drake", allKinds(),
		memory.DeezerArtist("Drake", 90),
		memory.DeezerTrack("Hotline Bling", "Drake", 80),
		memory.DeezerAlbum("Scorpion", "Drake", 70),
	)

	if len(got.entries) != 4 {
		t.Fatalf("want 4 entries, got %d: %+v", len(got.entries), got.entries)
	}
	want := []core.SpellingHintsEntry{
		{Term: "Drake", TermNorm: "drake", Kind: core.VocabKindArtist, Popularity: 90},
		{Term: "Hotline Bling - Drake", TermNorm: "hotline bling drake", Kind: core.VocabKindTrack, Popularity: 80},
		{Term: "Drake", TermNorm: "drake", Kind: core.VocabKindArtist, Popularity: 80},
		{Term: "Scorpion - Drake", TermNorm: "scorpion drake", Kind: core.VocabKindAlbum, Popularity: 70},
	}
	for _, w := range want {
		if !slices.Contains(got.entries, w) {
			t.Errorf("missing entry %+v in %+v", w, got.entries)
		}
	}
	for _, e := range got.entries {
		if e.Kind == core.VocabKindQuery || e.Term == "drake" {
			t.Errorf("the raw query must not be ingested, got %+v", e)
		}
	}
}

func TestSearchIngest_AResultOfAnotherKindIsIngestedAsAQuery(t *testing.T) {
	got := searchAndIngest(t, "chill mix", map[core.ResultKind]bool{core.ResultKindPlaylist: true},
		memory.Res(core.ResultKindPlaylist, "Chill Mix", "", core.ProviderDeezer),
	)

	if e := entryFor(t, got.entries, "Chill Mix"); e.Kind != core.VocabKindQuery {
		t.Errorf("playlist entry kind = %q, want %q", e.Kind, core.VocabKindQuery)
	}
}

func TestSearchIngest_IngestsOnlyTheTopShownResults(t *testing.T) {
	var results []core.SearchResult
	for _, name := range []string{"Drake A", "Drake B", "Drake C", "Drake D", "Drake E", "Drake F", "Drake G"} {
		results = append(results, memory.DeezerArtist(name, 0))
	}

	got := searchAndIngest(t, "drake", allKinds(), results...)

	if len(got.shown) <= vocabIngestTop {
		t.Fatalf("precondition: want more than %d shown results, got %d", vocabIngestTop, len(got.shown))
	}
	if len(got.entries) != vocabIngestTop {
		t.Fatalf("want %d entries, got %d: %+v", vocabIngestTop, len(got.entries), got.entries)
	}
	for i, e := range got.entries {
		if e.Term != got.shown[i].Title {
			t.Errorf("entry %d = %q, want the shown result %q", i, e.Term, got.shown[i].Title)
		}
	}
}

func TestSearchIngest_AnEmptyTitleIsIngestedAsAnEmptyTerm(t *testing.T) {
	untitled := memory.NewResult(
		core.ResultKindTrack,
		"",
		memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "untitled", URL: "https://x/untitled"}}),
	)
	queryWithNoRankableWord := "a"

	got := searchAndIngest(t, queryWithNoRankableWord, allKinds(), untitled)

	if len(got.entries) != 1 {
		t.Fatalf("want 1 entry, got %d: %+v", len(got.entries), got.entries)
	}
	if got.entries[0].Term != "" || got.entries[0].TermNorm != "" {
		t.Errorf("want the empty term ingested as-is, got %+v", got.entries[0])
	}
}

func TestSearchIngest_FewerResultsThanTheTopAreAllIngested(t *testing.T) {
	got := searchAndIngest(t, "drake", allKinds(),
		memory.DeezerArtist("Drake", 0),
	)

	if len(got.entries) != 1 {
		t.Fatalf("want 1 entry, got %d: %+v", len(got.entries), got.entries)
	}
}

func searchWithVocabularyStore(t *testing.T, store *memory.FakeVocabularyStore) {
	t.Helper()
	bg := memory.NewTracker(t)
	p := &memory.FakeProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{
		memory.DeezerArtist("Drake", 90),
	}}
	svc := searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, shell.NewCircuitBreaker(clock.Now), func(c *shell.Collaborators) { c.Vocabulary = store })
	q, err := core.NewSearchQuery("drake", allKinds(), everyResultOnOnePage)
	if err != nil {
		t.Fatalf("NewSearchQuery: %v", err)
	}
	if _, err := svc.Execute(t.Context(), memory.NewUser(), q); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	bg.Wait()
}

func TestSearchIngest_AFailedAddIsLoggedAndASuccessfulOneIsNot(t *testing.T) {
	const failed = `"msg":"search.v2.vocab_ingest_failed"`

	t.Run("failing store", func(t *testing.T) {
		logs := memory.CaptureLogs(t)
		searchWithVocabularyStore(t, &memory.FakeVocabularyStore{AddFn: func(core.SpellingHintsEntry) error { return errors.New("store down") }})

		if !strings.Contains(logs.String(), failed) {
			t.Errorf("logs = %s, want a vocab_ingest_failed warning", logs)
		}
	})
	t.Run("working store", func(t *testing.T) {
		logs := memory.CaptureLogs(t)
		searchWithVocabularyStore(t, &memory.FakeVocabularyStore{AddFn: func(core.SpellingHintsEntry) error { return nil }})

		if strings.Contains(logs.String(), failed) {
			t.Errorf("logs = %s, want no vocab_ingest_failed warning", logs)
		}
	})
}
