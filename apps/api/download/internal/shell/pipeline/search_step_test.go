package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/errtest"
	"altune/api/shared/music"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

type searchSource struct {
	name   core.SourceName
	found  []core.AudioCandidate
	err    error
	onFind func()

	mu       sync.Mutex
	requests []core.FindRequest
}

func (s *searchSource) Name() core.SourceName { return s.name }

func (s *searchSource) Find(_ context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.mu.Lock()
	s.requests = append(s.requests, req)
	s.mu.Unlock()
	if s.onFind != nil {
		s.onFind()
	}
	return s.found, s.err
}

func (s *searchSource) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, errors.New("fetch refused")
}

func (s *searchSource) seen() []core.FindRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]core.FindRequest(nil), s.requests...)
}

func runPipeline(ctx context.Context, registry *pipeline.SourceRegistry, ac *pipeline.AcquisitionContext) error {
	steps := coreStepsOver(registry, &objectStore{objects: map[core.AudioRef]string{}}, scratchfiles.New())
	return errtest.Surface(pipeline.RunPipeline(ctx, steps, ac))
}

func failedStep(t *testing.T, err error) *pipeline.StepError {
	t.Helper()
	var stepErr *pipeline.StepError
	if !errors.As(err, &stepErr) {
		t.Fatalf("err = %v, want a step error", err)
	}
	return stepErr
}

func TestSearchStep_CancelledMidSearch_ReportsCancellation(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"source error without ctx cause", errors.New("all sources failed")},
		{"sources swallowed the cancellation", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			source := &searchSource{name: "ytdlp", err: tt.err, onFind: cancel}

			err := runPipeline(ctx, pipeline.NewSourceRegistry(source), &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Song", Artist: "Artist"}})

			if failedStep(t, err).Step != "search" {
				t.Errorf("failed step = %v, want search", err)
			}
			if got := pipeline.FailureCodeOf(err); got != string(music.FailureAcquisitionCancelled) {
				t.Errorf("FailureCodeOf = %q, want %q", got, music.FailureAcquisitionCancelled)
			}
		})
	}
}

func TestSearchStep_Execute(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{
		downloadtest.Candidate(
			"https://youtube.com/watch?v=abcAAAAAAAA",
			downloadtest.WithTitle("Artist - Song Title"),
			downloadtest.WithDuration(200),
			downloadtest.WithChannel("Artist - Topic"),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(1_000_000),
		),
		downloadtest.Candidate(
			"https://youtube.com/watch?v=defAAAAAAAA",
			downloadtest.WithTitle("Artist - Song Title (Lyrics)"),
			downloadtest.WithDuration(201),
			downloadtest.WithChannel("LyricsChannel"),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(500_000),
		),
	}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Song Title", Artist: "Artist"}}

	_ = runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)

	if len(ac.Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(ac.Candidates))
	}
	if ac.Candidates[0].URL != "https://youtube.com/watch?v=abcAAAAAAAA" {
		t.Errorf("candidate[0].URL = %q, want %q", ac.Candidates[0].URL, "https://youtube.com/watch?v=abcAAAAAAAA")
	}
	if ac.Candidates[1].URL != "https://youtube.com/watch?v=defAAAAAAAA" {
		t.Errorf("candidate[1].URL = %q, want %q", ac.Candidates[1].URL, "https://youtube.com/watch?v=defAAAAAAAA")
	}
}

func TestSearchStep_Execute_NoCandidates(t *testing.T) {
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Nonexistent Song", Artist: "Nobody"}}

	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(&searchSource{name: "ytdlp", found: []core.AudioCandidate{}}), ac)

	step := failedStep(t, err)
	if step.Step != "search" || step.Err.Error() != "no candidates found" {
		t.Errorf("err = %v, want search failing with %q", err, "no candidates found")
	}
}

func TestSearchStep_Execute_SearchError_NoCandidates(t *testing.T) {
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Some Song", Artist: "Some Artist"}}

	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(&searchSource{name: "ytdlp", err: errors.New("network timeout")}), ac)

	if failedStep(t, err).Step != "search" {
		t.Fatalf("err = %v, want the search step to fail", err)
	}
	if !strings.Contains(err.Error(), "network timeout") {
		t.Errorf("error = %q, want the underlying source failure preserved for the log", err)
	}
	if got := pipeline.FailureCodeOf(err); got != "no_match_found" {
		t.Errorf("client-facing reason = %q, want %q", got, "no_match_found")
	}
}

func TestSearchStep_Execute_DeduplicatesByURL(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{
		downloadtest.Candidate(
			"https://youtube.com/watch?v=sameSameSam",
			downloadtest.WithTitle("Artist - Song"),
			downloadtest.WithDuration(200),
			downloadtest.WithChannel("ArtistVEVO"),
			downloadtest.WithCategories([]string{"Music"}),
		),
	}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Song", Artist: "Artist", Album: "Album", ISRC: "US1234567890"}}

	_ = runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)

	if len(ac.Candidates) != 1 {
		t.Errorf("expected 1 deduplicated candidate, got %d", len(ac.Candidates))
	}
}

func TestSearchStep_Name(t *testing.T) {
	if got := pipeline.NewSearchStep(nil).Name(); got != "search" {
		t.Errorf("Name() = %q, want %q", got, "search")
	}
}

func searchWithAllExcluded(t *testing.T, down *searchSource) error {
	t.Helper()
	const url = "https://example.com/a"
	healthy := &searchSource{name: "healthy", found: []core.AudioCandidate{downloadtest.Candidate(url)}}
	ac := &pipeline.AcquisitionContext{Replace: pipeline.ReplaceState{ExcludeKeys: []core.SourceKey{sourcekey.Of(url)}}}
	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(down, healthy), ac)
	if failedStep(t, err).Step != "search" {
		t.Fatalf("err = %v, want the search step to fail", err)
	}
	return err
}

func throttled() *searchSource {
	return &searchSource{name: "down", err: &core.SourceUnavailableError{Source: "down", Err: errors.New("429")}}
}

func TestSearchStep_OutageWithAllExcluded_IsTransient(t *testing.T) {
	err := searchWithAllExcluded(t, throttled())

	if !core.IsSourceUnavailable(err) || pipeline.FailureCodeOf(err) != string(music.FailureSourceUnavailable) {
		t.Fatalf("err = %v, want a transient source-unavailable failure", err)
	}
}

func TestSearchStep_PlainSourceErrorWithAllExcluded_StaysPermanent(t *testing.T) {
	err := searchWithAllExcluded(t, &searchSource{name: "down", err: errors.New("exit 1")})

	if core.IsSourceUnavailable(err) || pipeline.FailureCodeOf(err) != string(music.FailureNoMatchFound) {
		t.Fatalf("err = %v, want a permanent no-match failure", err)
	}
}

func TestSearchStep_HealthySourcesWithNothingNewFailAsNoMatchFound(t *testing.T) {
	err := searchWithAllExcluded(t, &searchSource{name: "quiet"})

	if step := failedStep(t, err); step.Step != "search" || step.Err.Error() != "no candidates found" {
		t.Errorf("err = %v, want search failing with %q", err, "no candidates found")
	}
	if got := pipeline.FailureCodeOf(err); got != "no_match_found" || core.IsSourceUnavailable(err) {
		t.Errorf("failure code = %q, want permanent no_match_found", got)
	}
}

func searchedWith(t *testing.T, ac *pipeline.AcquisitionContext) core.FindRequest {
	t.Helper()
	source := &searchSource{name: "ytdlp"}
	_ = runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)
	seen := source.seen()
	if len(seen) == 0 {
		t.Fatal("the source was never searched")
	}
	return seen[0]
}

func TestSearchStep_TheRequestCarriesTheCatalogPins(t *testing.T) {
	explicit := false
	sources := []core.CatalogSource{{Provider: "ytmusic", ExternalID: "dQw4w9WgXcQ"}}

	req := searchedWith(t, &pipeline.AcquisitionContext{Track: pipeline.TrackRef{CatalogSources: sources, CatalogExplicit: &explicit}})

	if len(req.CatalogSources) != 1 || req.CatalogSources[0] != sources[0] {
		t.Errorf("CatalogSources = %v, want %v", req.CatalogSources, sources)
	}
	if req.CatalogExplicit == nil || *req.CatalogExplicit {
		t.Errorf("CatalogExplicit = %v, want false", req.CatalogExplicit)
	}
	if bare := searchedWith(t, &pipeline.AcquisitionContext{}); bare.CatalogSources != nil || bare.CatalogExplicit != nil {
		t.Errorf("unpinned track yields pins: %+v", bare)
	}
}

func TestSearchStep_TheRequestHintsTheResolvedISRCWhenTheTrackHasNone(t *testing.T) {
	guessed := &pipeline.AcquisitionContext{Identity: core.ResolvedRecording{ISRC: "CAA509814003"}}
	owned := &pipeline.AcquisitionContext{
		Track:    pipeline.TrackRef{ISRC: "USWB19901214"},
		Identity: core.ResolvedRecording{ISRC: "DEUM71724939"},
	}

	if got := searchedWith(t, guessed).ISRC; got != "CAA509814003" {
		t.Errorf("hint = %q, want the resolved ISRC", got)
	}
	if got := searchedWith(t, owned).ISRC; got != "USWB19901214" {
		t.Errorf("hint = %q, want the track's own ISRC over the resolver's", got)
	}
}

func TestSearchStep_AFallbackOnlyPassStaysAFallbackOnlyPass(t *testing.T) {
	first := &searchSource{name: "first", found: []core.AudioCandidate{downloadtest.Candidate("u1", downloadtest.WithTitle("Blinding Lights"))}}
	fallback := &searchSource{name: "fallback", found: []core.AudioCandidate{downloadtest.Candidate("u2", downloadtest.WithTitle("Blinding Lights"))}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Song Title", Artist: "Artist"}, Pass: pipeline.PassFallbackOnly}

	_ = runPipeline(t.Context(), pipeline.NewSourceRegistryWithFallback([]ports.AudioSource{first}, []ports.AudioSource{fallback}), ac)

	if got := len(first.seen()); got != 0 {
		t.Errorf("first tier finds = %d, want 0: a fallback-only pass skips the first tier", got)
	}
	if ac.Pass != pipeline.PassFallbackOnly {
		t.Errorf("Pass = %v, want the fallback-only pass kept after its search", ac.Pass)
	}
}

func TestSearchStep_AResolvedFallbackHitDoesNotMarkTheFallbackSkipped(t *testing.T) {
	first := &searchSource{name: "first", found: []core.AudioCandidate{downloadtest.Candidate("u1", downloadtest.WithTitle("Blinding Lights"))}}
	fallback := &searchSource{name: "fallback", found: []core.AudioCandidate{downloadtest.Candidate(
		"u2",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithKind(core.KindOfficialAudio),
	)}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Song Title", Artist: "Artist"}}

	err := runPipeline(t.Context(), pipeline.NewSourceRegistryWithFallback([]ports.AudioSource{first}, []ports.AudioSource{fallback}), ac)

	if step := failedStep(t, err).Step; step == "search" {
		t.Fatalf("failed step = %v, want the search to succeed and a later step to stop the run", err)
	}
	if got := len(fallback.seen()); got != 1 {
		t.Fatalf("fallback finds = %d, want 1: the fallback tier ran", got)
	}
	if ac.Pass == pipeline.PassFallbackSkipped {
		t.Error("Pass = fallback skipped, want not: the fallback ran, only its candidate is resolved")
	}
}

func TestSearchStep_OutageWithOnlyStoredFileMatch_IsSourceUnavailable(t *testing.T) {
	healthy := &searchSource{name: "healthy", found: []core.AudioCandidate{matchingCandidate}}
	ac := &pipeline.AcquisitionContext{
		Track:   blindingLightsRef(),
		Replace: pipeline.ReplaceState{ExcludeKeys: []core.SourceKey{sourcekey.Of(matchingCandidate.URL)}},
	}

	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(throttled(), healthy), ac)

	if failedStep(t, err).Step != "search" || !core.IsSourceUnavailable(err) {
		t.Fatalf("err = %v, want search failing as source-unavailable", err)
	}
}

func TestSearchStep_FirstTierHoldingOnlyTheStoredFileStillOpensTheFallbackTier(t *testing.T) {
	storedArtTrack := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=TB0z2HVFxEE",
		downloadtest.WithTitle("Phone (Interlude)"),
		downloadtest.WithDuration(112),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithArtists([]string{"SLAYR"}),
	)
	first := &searchSource{name: "ytmsearch", found: []core.AudioCandidate{storedArtTrack}}
	fallback := &searchSource{name: "ytdlp"}
	ac := &pipeline.AcquisitionContext{
		Track:   pipeline.TrackRef{Title: "Phone (Interlude)", Artist: "SLAYR", CatalogDuration: music.KnownTrackLength(128)},
		Replace: pipeline.ReplaceState{ExcludeKeys: []core.SourceKey{sourcekey.Of(storedArtTrack.URL)}},
	}

	_ = runPipeline(t.Context(), pipeline.NewSourceRegistryWithFallback([]ports.AudioSource{first}, []ports.AudioSource{fallback}), ac)

	seen := fallback.seen()
	if len(seen) != 1 || seen[0].Tier != core.TierFallbackOnly {
		t.Fatalf("fallback requests = %+v, want one fallback-only search after the first tier held only the stored file", seen)
	}
}
