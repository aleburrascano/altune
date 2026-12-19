package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
)

type fakeAlbumSearcher struct {
	results []core.SearchResult
}

func (f *fakeAlbumSearcher) Name() core.Provider { return core.ProviderDeezer }
func (f *fakeAlbumSearcher) SupportedKinds() map[core.ResultKind]bool {
	return map[core.ResultKind]bool{core.ResultKindAlbum: true}
}

func (f *fakeAlbumSearcher) Search(_ context.Context, _ string, _ map[core.ResultKind]bool) ([]core.SearchResult, error) {
	return f.results, nil
}

func TestGetAlbumTracks_fallbackSkipsWrongArtist(t *testing.T) {
	var fetchedID string
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(_ context.Context, _ core.Provider, id string) ([]core.SearchResult, error) {
			fetchedID = id
			return []core.SearchResult{memory.NewResult(
				core.ResultKindTrack,
				"Like Lil Mexico",
				memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "cht"}}),
			)}, nil
		},
	}
	searcher := &fakeAlbumSearcher{results: []core.SearchResult{
		memory.AlbumSearchResult("Chase Fetti", "999"),
		memory.AlbumSearchResult("Che", "111"),
	}}
	svc := searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer}, searchtest.AlbumFallbackSearcher(searcher))

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip", Artist: "Che"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fetchedID != "111" {
		t.Fatalf("fetched deezer album %q, want 111 (Che, not Chase Fetti's 999)", fetchedID)
	}
	if len(resp.Items) != 1 || resp.Items[0].Title != "Like Lil Mexico" {
		t.Fatalf("items = %+v, want Che's tracklist", resp.Items)
	}
}

func TestGetAlbumTracks_fallbackNoArtistMatchReturnsEmpty(t *testing.T) {
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			t.Fatal("must not fetch a wrong-artist album")
			return nil, nil
		},
	}
	searcher := &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumSearchResult("Chase Fetti", "999")}}
	svc := searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer}, searchtest.AlbumFallbackSearcher(searcher))

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip", Artist: "Che"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Items) != 0 {
		t.Fatalf("items = %d, want 0 (no artist match → empty, not wrong)", len(resp.Items))
	}
}

func TestGetAlbumTracksService_ExecuteRequest(t *testing.T) {
	sampleTracks := sampleTrackResults("", "Track 1", "Track 2", "Track 3")
	cases := contentCases(t, sampleTracks, "album-123", "album-err", func(fetch fetchContent) map[core.Provider]ports.AlbumContentProvider {
		return map[core.Provider]ports.AlbumContentProvider{
			core.ProviderDeezer: &memory.AlbumContentProvider{GetAlbumTracksFn: fetch},
		}
	})

	runContentCases(t, cases, func(t *testing.T, c contentCase[ports.AlbumContentProvider]) (*shell.ContentFetchResponse, error) {
		svc := searchtest.NewAlbumTracks(t, c.providers)
		return svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: c.providerName, ExternalID: c.externalID, Limit: c.limit})
	})
}

const fallbackServedEvent = "album_tracks.deezer_fallback_served"

func albumTracksFallbackRequest() shell.AlbumTracksRequest {
	return shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip", Artist: "Che"}
}

func albumTracksWithFailingPrimary(t testing.TB, primaryErr error, deezer ports.AlbumContentProvider, searcher ports.SearchProvider) *shell.GetAlbumTracksService {
	return searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{
		core.ProviderSoundCloud: &memory.AlbumContentProvider{
			GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
				return nil, primaryErr
			},
		},
		core.ProviderDeezer: deezer,
	}, searchtest.AlbumFallbackSearcher(searcher))
}

func unfetchableAlbumProvider(t *testing.T) *memory.AlbumContentProvider {
	t.Helper()
	return &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			t.Error("no album may be fetched once the fallback search found nothing")
			return nil, nil
		},
	}
}

func fallbackServedRecord(t *testing.T, logs *bytes.Buffer) map[string]any {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			continue
		}
		if record["msg"] == fallbackServedEvent {
			return record
		}
	}
	t.Fatalf("no %q record logged, got %s", fallbackServedEvent, logs.String())
	return nil
}

func TestGetAlbumTracks_fallbacklessAnswerCarriesPrimaryStatus(t *testing.T) {
	cases := []struct {
		name       string
		primaryErr error
		want       core.ProviderStatus
	}{
		{name: "upstream 503", primaryErr: memory.UpstreamStatusError(503), want: core.ProviderStatusError},
		{name: "upstream 429", primaryErr: memory.UpstreamStatusError(429), want: core.ProviderStatusRateLimited},
		{name: "upstream timeout", primaryErr: fmt.Errorf("fetch: %w", context.DeadlineExceeded), want: core.ProviderStatusTimeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := albumTracksWithFailingPrimary(t, tc.primaryErr, unfetchableAlbumProvider(t), erroringAlbumSearcher{})

			resp, err := svc.ExecuteRequest(t.Context(), albumTracksFallbackRequest())
			if err != nil {
				t.Fatalf("a failed fallback must degrade, not propagate: %v", err)
			}
			if resp.Status != tc.want {
				t.Errorf("status = %v, want %v (the primary's failure, not a healthy empty album)", resp.Status, tc.want)
			}
			if resp.ProviderName != core.ProviderSoundCloud {
				t.Errorf("provider = %v, want soundcloud (the provider that failed)", resp.ProviderName)
			}
		})
	}
}

func TestGetAlbumTracks_everyEmptyFallbackCarriesPrimaryStatus(t *testing.T) {
	emptyTracklist := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return nil, nil
		},
	}
	cases := []struct {
		name     string
		searcher ports.SearchProvider
		deezer   ports.AlbumContentProvider
	}{
		{name: "search errored", searcher: erroringAlbumSearcher{}, deezer: unfetchableAlbumProvider(t)},
		{name: "search matched nothing", searcher: &fakeAlbumSearcher{}, deezer: unfetchableAlbumProvider(t)},
		{name: "search matched another artist", searcher: &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumSearchResult("Chase Fetti", "999")}}, deezer: unfetchableAlbumProvider(t)},
		{name: "candidate has no tracklist", searcher: &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumSearchResult("Che", "111")}}, deezer: emptyTracklist},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := albumTracksWithFailingPrimary(t, memory.UpstreamStatusError(503), tc.deezer, tc.searcher)

			resp, err := svc.ExecuteRequest(t.Context(), albumTracksFallbackRequest())
			if err != nil {
				t.Fatalf("a failed fallback must degrade, not propagate: %v", err)
			}
			if resp.Status != core.ProviderStatusError || len(resp.Items) != 0 {
				t.Errorf("resp = %v/%d items, want the primary's error status and no items", resp.Status, len(resp.Items))
			}
		})
	}
}

func TestGetAlbumTracks_servedFallbackNamesTheProviderItStoodInFor(t *testing.T) {
	logs := memory.CaptureProductionLogs(t)
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.NewResult(
				core.ResultKindTrack,
				"Like Lil Mexico",
				memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "cht"}}),
			)}, nil
		},
	}
	searcher := &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumSearchResult("Che", "111")}}
	svc := albumTracksWithFailingPrimary(t, memory.UpstreamStatusError(503), deezer, searcher)

	resp, err := svc.ExecuteRequest(t.Context(), albumTracksFallbackRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != core.ProviderStatusOK || len(resp.Items) != 1 {
		t.Fatalf("resp = %v/%d items, want OK and the fallback tracklist", resp.Status, len(resp.Items))
	}
	if resp.ProviderName != core.ProviderDeezer || resp.FallbackFrom != core.ProviderSoundCloud {
		t.Errorf("provider = %v, fallback_from = %v, want deezer standing in for soundcloud",
			resp.ProviderName, resp.FallbackFrom)
	}
	record := fallbackServedRecord(t, logs)
	if record["requested_provider"] != core.ProviderSoundCloud.String() {
		t.Errorf("logged requested_provider = %v, want soundcloud", record["requested_provider"])
	}
}

func TestGetAlbumTracks_primaryAnswerIsNotMarkedAsAFallback(t *testing.T) {
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.NewResult(
				core.ResultKindTrack,
				"T",
				memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "t"}}),
			)}, nil
		},
	}
	svc := albumTracksSvc(t, deezer, &fakeAlbumSearcher{})

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderDeezer, ExternalID: "d-1", Title: "Empty Clip"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.FallbackFrom != "" {
		t.Errorf("fallback_from = %q, want none (deezer answered for itself)", resp.FallbackFrom)
	}
}

type fakeTrackFeatured struct {
	byID map[string][]core.FeaturedArtist
	err  error
}

func (f fakeTrackFeatured) LookupTrackFeatured(_ context.Context, id string) ([]core.FeaturedArtist, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.byID[id], nil
}

func (fakeTrackFeatured) ResolveID(context.Context, core.ResultKind, string, string) (string, error) {
	return "", nil
}

func featuredOf(track core.SearchResult) []core.FeaturedArtist {
	return track.Extras.FeaturedArtists
}

func deezerAlbum(t testing.TB, tracks []core.SearchResult, opts ...searchtest.AlbumTracksPart) *shell.GetAlbumTracksService {
	deezer := &memory.AlbumContentProvider{Results: tracks}
	return searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer}, opts...)
}

func albumTrackItems(t *testing.T, svc *shell.GetAlbumTracksService) []core.SearchResult {
	t.Helper()
	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderDeezer, ExternalID: "d-album"})
	if err != nil {
		t.Fatalf("ExecuteRequest: %v", err)
	}
	if resp.Status != core.ProviderStatusOK {
		t.Fatalf("status = %v, want ok", resp.Status)
	}
	return resp.Items
}

func TestGetAlbumTracks_DeezerTracksTakeTheirFeaturedArtists(t *testing.T) {
	t.Run("stamps featured onto deezer tracks", func(t *testing.T) {
		svc := deezerAlbum(t, []core.SearchResult{memory.TrackResult(core.ProviderDeezer, "1", "Singapore", ""), memory.TrackResult(core.ProviderDeezer, "2", "Lose It", "")},
			searchtest.AlbumFeatured(fakeTrackFeatured{
				byID: map[string][]core.FeaturedArtist{
					"1": {{Name: "Destroy Lonely", DeezerID: 99, Role: "featured"}},
				},
			}))
		items := albumTrackItems(t, svc)

		if feats := featuredOf(items[0]); len(feats) != 1 || feats[0].Name != "Destroy Lonely" || feats[0].DeezerID != 99 {
			t.Fatalf("track 0 featured = %v", items[0].Extras.FeaturedArtists)
		}
		if present := len(items[1].Extras.FeaturedArtists) > 0; present {
			t.Errorf("track 1 should have no featured, got %v", items[1].Extras.FeaturedArtists)
		}
	})

	t.Run("lookup error degrades to no features", func(t *testing.T) {
		svc := deezerAlbum(t, []core.SearchResult{memory.TrackResult(core.ProviderDeezer, "1", "X", "")}, searchtest.AlbumFeatured(fakeTrackFeatured{err: errors.New("rate limited")}))
		items := albumTrackItems(t, svc)
		if len(items) != 1 {
			t.Fatalf("items = %d, want the track served without features", len(items))
		}
		if present := len(items[0].Extras.FeaturedArtists) > 0; present {
			t.Errorf("expected no featured on error, got %v", items[0].Extras.FeaturedArtists)
		}
	})

	t.Run("no lookup configured serves the tracks as they are", func(t *testing.T) {
		items := albumTrackItems(t, deezerAlbum(t, []core.SearchResult{memory.TrackResult(core.ProviderDeezer, "1", "X", "")}))
		if len(items) != 1 {
			t.Fatalf("items = %d, want the track served", len(items))
		}
		if present := len(items[0].Extras.FeaturedArtists) > 0; present {
			t.Errorf("no lookup configured, yet featured = %v", items[0].Extras.FeaturedArtists)
		}
	})
}

type albumTracksArgs struct {
	providers map[core.Provider]ports.AlbumContentProvider
	featured  shell.FeaturedEnrichment
	fallback  shell.AlbumFallback
	breaker   *shell.CircuitBreaker
}

func completeAlbumTracksArgs() albumTracksArgs {
	return albumTracksArgs{
		providers: map[core.Provider]ports.AlbumContentProvider{},
		featured:  shell.NoFeaturedEnrichment{},
		fallback:  shell.NoAlbumFallback{},
		breaker:   shell.NewCircuitBreaker(clock.Now),
	}
}

func (a albumTracksArgs) build() (*shell.GetAlbumTracksService, error) {
	svc, err := shell.NewGetAlbumTracksService(a.providers, a.featured, a.fallback, a.breaker)
	return svc, errtest.Surface(err)
}

func TestNewGetAlbumTracksService_RefusesEveryMissingCollaborator(t *testing.T) {
	if _, err := completeAlbumTracksArgs().build(); err != nil {
		t.Fatalf("complete collaborators refused: %v", err)
	}
	cases := map[string]struct {
		without func(*albumTracksArgs)
		named   string
	}{
		"providers": {func(a *albumTracksArgs) { a.providers = nil }, "providers"},
		"featured":  {func(a *albumTracksArgs) { a.featured = nil }, "featured enrichment"},
		"fallback":  {func(a *albumTracksArgs) { a.fallback = nil }, "album fallback"},
		"breaker":   {func(a *albumTracksArgs) { a.breaker = nil }, "circuit breaker"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			args := completeAlbumTracksArgs()
			tc.without(&args)

			svc, err := args.build()

			if !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || svc != nil {
				t.Fatalf("svc = %v, err = %v, want artistpage.ErrCollaboratorRequired and no service", svc, err)
			}
			if !strings.Contains(err.Error(), tc.named) {
				t.Errorf("err = %q, want it to name %q", err, tc.named)
			}
		})
	}
}

func TestNewAlbumCollaborators_RefuseTheirOwnMissingParts(t *testing.T) {
	if _, err := shell.NewDeezerFeaturedEnrichment(nil, shell.NewCircuitBreaker(clock.Now)); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "featured lookup") {
		t.Errorf("enrichment without a lookup: err = %v, want artistpage.ErrCollaboratorRequired naming the featured lookup", err)
	}
	if _, err := shell.NewDeezerFeaturedEnrichment(fakeTrackFeatured{}, nil); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "circuit breaker") {
		t.Errorf("enrichment without a breaker: err = %v, want artistpage.ErrCollaboratorRequired naming the circuit breaker", err)
	}
	if _, err := shell.NewSearchAlbumFallback(nil, shell.NewCircuitBreaker(clock.Now)); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "search provider") {
		t.Errorf("fallback without a searcher: err = %v, want artistpage.ErrCollaboratorRequired naming the search provider", err)
	}
	if _, err := shell.NewSearchAlbumFallback(&fakeAlbumSearcher{}, nil); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "circuit breaker") {
		t.Errorf("fallback without a breaker: err = %v, want artistpage.ErrCollaboratorRequired naming the circuit breaker", err)
	}
}

func TestNoFeaturedEnrichment_ServesTheTracksAsTheyAreAndLeavesTheBreakerUntouched(t *testing.T) {
	breaker := shell.NewCircuitBreaker(clock.Now)
	before := breaker.Snapshot(core.ProviderDeezer)
	deezer := &memory.AlbumContentProvider{Results: []core.SearchResult{memory.TrackResult(core.ProviderDeezer, "1", "Singapore", ""), memory.TrackResult(core.ProviderDeezer, "2", "Lose It", "")}}
	svc, err := shell.NewGetAlbumTracksService(
		map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer},
		shell.NoFeaturedEnrichment{}, shell.NoAlbumFallback{}, breaker)
	if err != nil {
		t.Fatalf("NewGetAlbumTracksService: %v", err)
	}

	items := albumTrackItems(t, svc)

	if len(items) != 2 {
		t.Fatalf("items = %d, want both tracks served", len(items))
	}
	for i, item := range items {
		if present := len(item.Extras.FeaturedArtists) > 0; present {
			t.Errorf("track %d featured = %v, want none", i, item.Extras.FeaturedArtists)
		}
	}
	if after := breaker.Snapshot(core.ProviderDeezer); after != before {
		t.Errorf("deezer circuit = %+v, want %+v: no lookup may be recorded", after, before)
	}
}

func TestNoAlbumFallback_ReturnsTheDegradedPrimaryAnswer(t *testing.T) {
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			t.Error("the Deezer album may not be fetched when no fallback is configured")
			return nil, nil
		},
	}
	svc, err := shell.NewGetAlbumTracksService(
		map[core.Provider]ports.AlbumContentProvider{
			core.ProviderSoundCloud: &memory.AlbumContentProvider{
				GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
					return nil, memory.ErrUpstreamDown
				},
			},
			core.ProviderDeezer: deezer,
		},
		shell.NoFeaturedEnrichment{}, shell.NoAlbumFallback{}, shell.NewCircuitBreaker(clock.Now))
	if err != nil {
		t.Fatalf("NewGetAlbumTracksService: %v", err)
	}

	resp, err := svc.ExecuteRequest(t.Context(), albumTracksFallbackRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status == core.ProviderStatusOK || len(resp.Items) != 0 || resp.ProviderName != core.ProviderSoundCloud {
		t.Errorf("status = %v, items = %d, provider = %v, want the degraded soundcloud answer with no tracks", resp.Status, len(resp.Items), resp.ProviderName)
	}
}

type erroringAlbumSearcher struct{}

func (erroringAlbumSearcher) Name() core.Provider { return core.ProviderDeezer }
func (erroringAlbumSearcher) SupportedKinds() map[core.ResultKind]bool {
	return map[core.ResultKind]bool{core.ResultKindAlbum: true}
}

func (erroringAlbumSearcher) Search(context.Context, string, map[core.ResultKind]bool) ([]core.SearchResult, error) {
	return nil, errors.New("search down")
}

func albumTracksSvc(t testing.TB, deezer ports.AlbumContentProvider, searcher ports.SearchProvider) *shell.GetAlbumTracksService {
	return searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer}, searchtest.AlbumFallbackSearcher(searcher))
}

func TestGetAlbumTracks_fallbackArtistGuardFoldsDiacritics(t *testing.T) {
	var fetchedID string
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(_ context.Context, _ core.Provider, id string) ([]core.SearchResult, error) {
			fetchedID = id
			return []core.SearchResult{memory.NewResult(
				core.ResultKindTrack,
				"T",
				memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "t"}}),
			)}, nil
		},
	}
	searcher := &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumSearchResult("Ché", "42")}}
	svc := albumTracksSvc(t, deezer, searcher)

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip", Artist: "Che"})
	if err != nil {
		t.Fatal(err)
	}
	if fetchedID != "42" || len(resp.Items) != 1 {
		t.Fatalf("fetched %q items %d, want the accented-subtitle album accepted", fetchedID, len(resp.Items))
	}
}

func TestGetAlbumTracks_fallbackArtistGuardRejectsFeatTaggedSubtitle(t *testing.T) {
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			t.Error("guard unexpectedly accepted the feat-tagged subtitle (known false negative fixed?)")
			return nil, nil
		},
	}
	searcher := &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumSearchResult("Che feat. Lil X", "42")}}
	svc := albumTracksSvc(t, deezer, searcher)

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip", Artist: "Che"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 0 {
		t.Fatalf("items = %d, want 0 (feat-tagged subtitle is skipped by the exact-match guard)", len(resp.Items))
	}
}

func TestGetAlbumTracks_fallbackNoArtistTakesFirstCandidate(t *testing.T) {
	var fetchedID string
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(_ context.Context, _ core.Provider, id string) ([]core.SearchResult, error) {
			fetchedID = id
			return []core.SearchResult{memory.NewResult(
				core.ResultKindTrack,
				"T",
				memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "t"}}),
			)}, nil
		},
	}
	searcher := &fakeAlbumSearcher{results: []core.SearchResult{
		memory.NewResult(core.ResultKindAlbum, "Empty Clip", memory.WithSubtitle("Whoever")),
		memory.AlbumSearchResult("Chase Fetti", "999"),
	}}
	svc := albumTracksSvc(t, deezer, searcher)

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip"})
	if err != nil {
		t.Fatal(err)
	}
	if fetchedID != "999" || len(resp.Items) != 1 {
		t.Fatalf("fetched %q items %d, want the first SOURCED candidate fetched", fetchedID, len(resp.Items))
	}
}

func TestGetAlbumTracks_fallbackSearcherErrorKeepsTheRequestedProvidersFailure(t *testing.T) {
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			t.Error("no album may be fetched when the fallback search errored")
			return nil, nil
		},
	}
	svc := albumTracksSvc(t, deezer, erroringAlbumSearcher{})

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip", Artist: "Che"})
	if err != nil {
		t.Fatalf("fallback search failure must degrade, not propagate: %v", err)
	}
	if len(resp.Items) != 0 {
		t.Fatalf("items = %d, want 0", len(resp.Items))
	}
	if resp.ProviderName != core.ProviderSoundCloud || !resp.Unserved {
		t.Errorf("resp = %v/unserved %v, want the requested provider's own failure kept",
			resp.ProviderName, resp.Unserved)
	}
}

func TestGetAlbumTracks_fallbackSkipsCandidateWithNoTracks(t *testing.T) {
	fetched := []string{}
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(_ context.Context, _ core.Provider, id string) ([]core.SearchResult, error) {
			fetched = append(fetched, id)
			if id == "111" {
				return nil, nil
			}
			return []core.SearchResult{memory.NewResult(
				core.ResultKindTrack,
				"T",
				memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "t"}}),
			)}, nil
		},
	}
	searcher := &fakeAlbumSearcher{results: []core.SearchResult{
		memory.AlbumSearchResult("Che", "111"),
		memory.AlbumSearchResult("Che", "222"),
	}}
	svc := albumTracksSvc(t, deezer, searcher)

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderSoundCloud, ExternalID: "sc-1", Title: "Empty Clip", Artist: "Che"})
	if err != nil {
		t.Fatal(err)
	}
	if len(fetched) != 2 || fetched[1] != "222" {
		t.Fatalf("fetched = %v, want the empty candidate skipped and the next tried", fetched)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("items = %d, want the second candidate's tracklist", len(resp.Items))
	}
}

func TestGetAlbumTracks_primaryEmptyWithNoTitleKeepsEmptyOK(t *testing.T) {
	deezer := &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return nil, nil
		},
	}
	svc := albumTracksSvc(t, deezer, &fakeAlbumSearcher{})

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{Provider: core.ProviderDeezer, ExternalID: "d-1"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != core.ProviderStatusOK || len(resp.Items) != 0 {
		t.Fatalf("resp = %v/%d items, want OK/0", resp.Status, len(resp.Items))
	}
}

type panickingTrackFeatured struct{ fakeTrackFeatured }

func (panickingTrackFeatured) LookupTrackFeatured(context.Context, string) ([]core.FeaturedArtist, error) {
	panic("featured lookup exploded")
}

func TestGetAlbumTracks_PanickingFeaturedLookupIsContained(t *testing.T) {
	items := albumTrackItems(t, deezerAlbum(t, []core.SearchResult{memory.TrackResult(core.ProviderDeezer, "1", "Singapore", "")}, searchtest.AlbumFeatured(panickingTrackFeatured{})))

	if len(items) != 1 {
		t.Fatalf("items = %d, want the track served despite the panicking lookup", len(items))
	}
	if present := len(items[0].Extras.FeaturedArtists) > 0; present {
		t.Errorf("featured should be unset after a panicking lookup, got %v", items[0].Extras.FeaturedArtists)
	}
}

func singleTrackDeezer() *memory.AlbumContentProvider {
	return &memory.AlbumContentProvider{
		GetAlbumTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.NewResult(
				core.ResultKindTrack,
				"Like Lil Mexico",
				memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "cht"}}),
			)}, nil
		},
	}
}

func TestGetAlbumTracks_fallbackRefusesSameArtistDifferentTitle(t *testing.T) {
	for _, artist := range []string{"Che", ""} {
		t.Run("artist="+artist, func(t *testing.T) {
			searcher := &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumResult(core.ProviderDeezer, "222", "Another Album", "Che")}}
			svc := albumTracksWithFailingPrimary(t, memory.UpstreamStatusError(503), singleTrackDeezer(), searcher)
			req := albumTracksFallbackRequest()
			req.Artist = artist

			resp, err := svc.ExecuteRequest(t.Context(), req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Status != core.ProviderStatusError || len(resp.Items) != 0 {
				t.Errorf("resp = %v/%d items, want the primary's error status and no items", resp.Status, len(resp.Items))
			}
		})
	}
}

func TestGetAlbumTracks_fallbackAcceptsTitleEquivalentUnderNormaliser(t *testing.T) {
	for _, title := range []string{"EMPTY CLIP", "Empty Clip (Deluxe Edition)"} {
		t.Run(title, func(t *testing.T) {
			searcher := &fakeAlbumSearcher{results: []core.SearchResult{memory.AlbumResult(core.ProviderDeezer, "111", title, "Che")}}
			svc := albumTracksWithFailingPrimary(t, memory.UpstreamStatusError(503), singleTrackDeezer(), searcher)

			resp, err := svc.ExecuteRequest(t.Context(), albumTracksFallbackRequest())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Status != core.ProviderStatusOK || len(resp.Items) != 1 {
				t.Errorf("resp = %v/%d items, want OK and the fallback tracklist", resp.Status, len(resp.Items))
			}
		})
	}
}

type countingTrackFeatured struct {
	fakeTrackFeatured
	calls *atomic.Int32
}

func (c countingTrackFeatured) LookupTrackFeatured(ctx context.Context, id string) ([]core.FeaturedArtist, error) {
	c.calls.Add(1)
	return c.fakeTrackFeatured.LookupTrackFeatured(ctx, id)
}

func spotifyTrackFeat(title string, featured ...string) core.SearchResult {
	r := memory.TrackResult(core.ProviderSpotify, "sp-"+title, title, "Drake")
	for _, name := range featured {
		r.Extras.FeaturedArtists = append(r.Extras.FeaturedArtists, core.FeaturedArtist{Name: name, Role: "featured"})
	}
	return r
}

func herLossService(t testing.TB, spotify *memory.AlbumContentProvider, lookups *atomic.Int32) *shell.GetAlbumTracksService {
	deezer := &memory.AlbumContentProvider{Results: []core.SearchResult{memory.TrackResult(core.ProviderDeezer, "1", "Rich Flex", ""), memory.TrackResult(core.ProviderDeezer, "2", "Solo", "")}}
	return searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer, core.ProviderSpotify: spotify}, searchtest.AlbumFeatured(countingTrackFeatured{
		fakeTrackFeatured: fakeTrackFeatured{byID: map[string][]core.FeaturedArtist{"1": {{Name: "21 Savage", DeezerID: 7, Role: "featured"}}}},
		calls:             lookups,
	}))
}

func TestGetAlbumTracks_featuredComeFromSpotifyWhenTheCardKnowsIt(t *testing.T) {
	var lookups atomic.Int32
	spotify := &memory.AlbumContentProvider{Results: []core.SearchResult{spotifyTrackFeat("Rich Flex", "21 Savage"), spotifyTrackFeat("Solo")}}
	svc := herLossService(t, spotify, &lookups)

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{
		Provider: core.ProviderDeezer, ExternalID: "d-her-loss",
		Known: map[core.Provider]string{core.ProviderSpotify: "sp-her-loss"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if feats := featuredOf(resp.Items[0]); len(feats) != 1 || feats[0].Name != "21 Savage" {
		t.Errorf("Rich Flex featured = %+v, want 21 Savage", feats)
	}
	if resp.Items[0].Sources[0].Provider != core.ProviderDeezer {
		t.Errorf("tracks came from %v, want the Deezer seed", resp.Items[0].Sources[0].Provider)
	}
	if n := lookups.Load(); n != 0 {
		t.Errorf("Deezer per-track lookups = %d, want 0", n)
	}
}

func TestGetAlbumTracks_featuredFallBackToDeezerWhenSpotifyFails(t *testing.T) {
	var lookups atomic.Int32
	svc := herLossService(t, &memory.AlbumContentProvider{Err: errors.New("spotify down")}, &lookups)

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{
		Provider: core.ProviderDeezer, ExternalID: "d-her-loss",
		Known: map[core.Provider]string{core.ProviderSpotify: "sp-her-loss"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if feats := featuredOf(resp.Items[0]); len(feats) != 1 || feats[0].DeezerID != 7 {
		t.Errorf("Rich Flex featured = %+v, want 21 Savage from Deezer", feats)
	}
	if n := lookups.Load(); n != 2 {
		t.Errorf("Deezer per-track lookups = %d, want 2", n)
	}
}

func TestGetAlbumTracks_deezerLooksUpOnlyTheTracksSpotifyCouldNotMatch(t *testing.T) {
	var lookups atomic.Int32
	deezer := &memory.AlbumContentProvider{Results: []core.SearchResult{
		memory.TrackResult(core.ProviderDeezer, "1", "Rich Flex", ""), memory.TrackResult(core.ProviderDeezer, "2", "Solo", ""), memory.TrackResult(core.ProviderDeezer, "3", "Spin Bout U (Bonus)", ""),
	}}
	spotify := &memory.AlbumContentProvider{Results: []core.SearchResult{spotifyTrackFeat("Rich Flex", "21 Savage"), spotifyTrackFeat("Solo")}}
	svc := searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer, core.ProviderSpotify: spotify}, searchtest.AlbumFeatured(countingTrackFeatured{
		fakeTrackFeatured: fakeTrackFeatured{byID: map[string][]core.FeaturedArtist{"3": {{Name: "21 Savage", DeezerID: 7, Role: "featured"}}}},
		calls:             &lookups,
	}))

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{
		Provider: core.ProviderDeezer, ExternalID: "d-her-loss",
		Known: map[core.Provider]string{core.ProviderSpotify: "sp-her-loss"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if n := lookups.Load(); n != 1 {
		t.Errorf("Deezer per-track lookups = %d, want 1 (only the bonus track Spotify lacks)", n)
	}
	if feats := featuredOf(resp.Items[2]); len(feats) != 1 {
		t.Errorf("bonus track featured = %+v, want 21 Savage from Deezer", feats)
	}
}

func TestGetAlbumTracks_spotifyMatchesTracksAcrossVersionSuffixStyles(t *testing.T) {
	var lookups atomic.Int32
	deezer := &memory.AlbumContentProvider{Results: []core.SearchResult{
		memory.TrackResult(core.ProviderDeezer, "1", "About A Girl (Live)", ""), memory.TrackResult(core.ProviderDeezer, "2", "Mama (2007 Remaster)", ""),
	}}
	spotify := &memory.AlbumContentProvider{Results: []core.SearchResult{spotifyTrackFeat("About A Girl - Live"), spotifyTrackFeat("Mama - 2007 Remaster")}}
	svc := searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{core.ProviderDeezer: deezer, core.ProviderSpotify: spotify}, searchtest.AlbumFeatured(countingTrackFeatured{calls: &lookups}))

	if _, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{
		Provider: core.ProviderDeezer, ExternalID: "d1",
		Known: map[core.Provider]string{core.ProviderSpotify: "sp1"},
	}); err != nil {
		t.Fatal(err)
	}

	if n := lookups.Load(); n != 0 {
		t.Errorf("Deezer per-track lookups = %d, want 0 (Spotify matched both tracks)", n)
	}
}

func TestGetAlbumTracks_exactTitleWinsOverTheSuffixlessMatch(t *testing.T) {
	deezer := &memory.AlbumContentProvider{Results: []core.SearchResult{
		memory.TrackResult(core.ProviderDeezer, "1", "Lithium", ""), memory.TrackResult(core.ProviderDeezer, "2", "Lithium - Live", ""),
	}}
	spotify := &memory.AlbumContentProvider{Results: []core.SearchResult{
		spotifyTrackFeat("Lithium"), spotifyTrackFeat("Lithium - Live", "Pat Smear"),
	}}
	svc := searchtest.NewAlbumTracks(t, map[core.Provider]ports.AlbumContentProvider{
		core.ProviderDeezer: deezer, core.ProviderSpotify: spotify,
	})

	resp, err := svc.ExecuteRequest(t.Context(), shell.AlbumTracksRequest{
		Provider: core.ProviderDeezer, ExternalID: "d1",
		Known: map[core.Provider]string{core.ProviderSpotify: "sp1"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if feats := featuredOf(resp.Items[0]); len(feats) != 0 {
		t.Errorf("studio Lithium featured = %+v, want none", feats)
	}
	if feats := featuredOf(resp.Items[1]); len(feats) != 1 {
		t.Errorf("live Lithium featured = %+v, want Pat Smear", feats)
	}
}
