package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

type lookups struct {
	isrc        ports.ISRCLookup
	recording   ports.RecordingLookup
	rerecording ports.RerecordingLookup
}

func newResolver(t testing.TB, search ports.RecordingSearch, with lookups) *pipeline.IdentityResolver {
	t.Helper()
	if with.isrc == nil {
		with.isrc = memory.NoopISRCLookup()
	}
	if with.recording == nil {
		with.recording = memory.NoopRecordingLookup()
	}
	if with.rerecording == nil {
		with.rerecording = memory.NoopRerecordingLookup()
	}
	resolver, err := pipeline.NewIdentityResolver(pipeline.ResolverPorts{
		Search: search, ISRC: with.isrc, Recording: with.recording, Rerecording: with.rerecording,
	})
	if err != nil {
		t.Fatalf("NewRecordingResolver: %v", err)
	}
	return resolver
}

func TestNewRecordingResolver_RefusesEachMissingPort(t *testing.T) {
	full := pipeline.ResolverPorts{
		Search:      downloadtest.SilentRecordingSearch(),
		ISRC:        memory.NoopISRCLookup(),
		Recording:   memory.NoopRecordingLookup(),
		Rerecording: memory.NoopRerecordingLookup(),
	}
	cases := map[string]func(*pipeline.ResolverPorts){
		"Search":      func(p *pipeline.ResolverPorts) { p.Search = nil },
		"ISRC":        func(p *pipeline.ResolverPorts) { p.ISRC = nil },
		"Recording":   func(p *pipeline.ResolverPorts) { p.Recording = nil },
		"Rerecording": func(p *pipeline.ResolverPorts) { p.Rerecording = nil },
	}
	for name, drop := range cases {
		t.Run(name, func(t *testing.T) {
			degraded := full
			drop(&degraded)

			resolver, err := pipeline.NewIdentityResolver(degraded)

			if !errors.Is(err, pipeline.ErrMissingResolverPort) || !strings.Contains(err.Error(), "Ports."+name) {
				t.Fatalf("err = %v, want ErrMissingRecordingResolverPort naming Ports.%s", err, name)
			}
			if resolver != nil {
				t.Errorf("resolver = %v, want nil beside the error", resolver)
			}
		})
	}
}

type stubSearcher struct {
	results []music.RecordingIdentity
}

func (s stubSearcher) SearchRecordings(context.Context, string, int) ([]music.RecordingIdentity, error) {
	return s.results, nil
}

type stubISRCLookup struct {
	recordings []core.ISRCRecording
	err        error
	calls      int
}

func (s *stubISRCLookup) RecordingsByISRC(context.Context, core.ISRC) ([]core.ISRCRecording, error) {
	s.calls++
	return s.recordings, s.err
}

type failingSearcher struct{}

func (failingSearcher) SearchRecordings(context.Context, string, int) ([]music.RecordingIdentity, error) {
	return nil, errors.New("search down")
}

func drinkingInLA() stubSearcher {
	return stubSearcher{results: []music.RecordingIdentity{{
		Title:           "Drinking in L.A.",
		Artist:          "Bran Van 3000",
		ISRC:            "CAA509814003",
		RecordingMBID:   "remix-mbid",
		DurationSeconds: 236,
	}}}
}

var drinkingQuery = music.RecordingIdentity{Title: "Drinking in L.A.", Artist: "Bran Van 3000", ISRC: "CAA509814003"}

func TestResolve_ISRCLookupFailureKeepsSearchIdentity(t *testing.T) {
	authority := &stubISRCLookup{err: errors.New("503")}
	resolver := newResolver(t, drinkingInLA(), lookups{isrc: authority})

	identity, err := resolver.Resolve(t.Context(), drinkingQuery)
	if err != nil || identity.MBID != "remix-mbid" {
		t.Errorf("identity = %+v, err = %v; want the search identity and no error", identity, err)
	}
}

func TestResolve_NoISRCSkipsTheLookup(t *testing.T) {
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "x"}}}
	resolver := newResolver(t, drinkingInLA(), lookups{isrc: authority})

	q := drinkingQuery
	q.ISRC = ""
	_, _ = resolver.Resolve(t.Context(), q)
	if authority.calls != 0 {
		t.Errorf("RecordingsByISRC called %d times without an ISRC", authority.calls)
	}
}

func TestResolve_ISRCAnchorsIdentityWhenSearchFails(t *testing.T) {
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "album-version", Duration: music.KnownTrackLength(237)}}}
	resolver := newResolver(t, failingSearcher{}, lookups{isrc: authority})

	identity, err := resolver.Resolve(t.Context(), drinkingQuery)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.MBID != "album-version" || identity.ISRC != "CAA509814003" || identity.Duration != music.KnownTrackLength(237) {
		t.Errorf("identity = %+v, want one built from the ISRC recording", identity)
	}
}

func TestResolve_SearchErrorSurfacesWithoutISRCAnswer(t *testing.T) {
	resolver := newResolver(t, failingSearcher{}, lookups{isrc: &stubISRCLookup{}})
	if _, err := resolver.Resolve(t.Context(), drinkingQuery); err == nil {
		t.Error("a search error with no ISRC recording to fall back on must surface")
	}
}

func TestResolve_ISRCAnchorsIdentityWhenSearchFindsNothing(t *testing.T) {
	empty := stubSearcher{}
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "album-version", Duration: music.KnownTrackLength(237)}}}
	resolver := newResolver(t, empty, lookups{isrc: authority})

	identity, err := resolver.Resolve(t.Context(), drinkingQuery)
	if err != nil || identity.MBID != "album-version" || identity.ISRC != "CAA509814003" {
		t.Errorf("identity = %+v, err = %v; want one built from the lone ISRC recording", identity, err)
	}
}

func TestResolve_SoleISRCRecordingMismatchDoubtsTheReference(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "5d6efd30", Duration: music.KnownTrackLength(235)}}}
	resolver := newResolver(t, drinkingInLA(), lookups{isrc: authority})

	identity, err := resolver.Resolve(t.Context(), drinkingQuery)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.MBID != "5d6efd30" {
		t.Errorf("MBID = %q, want the sole ISRC recording", identity.MBID)
	}
	if got, want := identity.MBIDs, []string{"5d6efd30"}; len(got) != len(want) || got[0] != core.MBID(want[0]) {
		t.Errorf("MBIDs = %v, want %v", got, want)
	}
	if !identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = false, want true: the search MBID was not registered to the ISRC")
	}
	if !strings.Contains(logs.String(), "acquisition.reference_doubted") {
		t.Errorf("expected acquisition.reference_doubted log, got:\n%s", logs.String())
	}
}

func TestResolve_FailedISRCLookupYieldsSearchMBIDAsTheOnlyReference(t *testing.T) {
	authority := &stubISRCLookup{err: errors.New("503")}
	resolver := newResolver(t, drinkingInLA(), lookups{isrc: authority})

	identity, err := resolver.Resolve(t.Context(), drinkingQuery)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got, want := identity.MBIDs, []string{"remix-mbid"}; len(got) != len(want) || got[0] != core.MBID(want[0]) {
		t.Errorf("MBIDs = %v, want %v", got, want)
	}
}

func TestResolve_NoISRCRecordingsYieldsEmptyMBIDsWhenSearchFindsNothing(t *testing.T) {
	empty := stubSearcher{}
	resolver := newResolver(t, empty, lookups{isrc: &stubISRCLookup{}})

	identity, err := resolver.Resolve(t.Context(), drinkingQuery)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(identity.MBIDs) != 0 {
		t.Errorf("MBIDs = %v, want empty when there is no MBID to reference", identity.MBIDs)
	}
}

func assertMBIDs(t *testing.T, got []core.MBID, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("MBIDs = %v, want %v", got, want)
	}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Fatalf("MBIDs = %v, want %v", got, want)
		}
	}
}

func TestResolve_ReferenceDoubtedLogCarriesSearchAnchoredAndISRC(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "5d6efd30", Duration: music.KnownTrackLength(235)}}}
	resolver := newResolver(t, drinkingInLA(), lookups{isrc: authority})

	if _, err := resolver.Resolve(t.Context(), drinkingQuery); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	var line string
	for _, l := range strings.Split(logs.String(), "\n") {
		if strings.Contains(l, "acquisition.reference_doubted") {
			line = l
		}
	}
	for _, want := range []string{"search_mbid=remix-mbid", "anchored_mbid=5d6efd30", "isrc=CAA509814003"} {
		if !strings.Contains(line, want) {
			t.Errorf("reference_doubted log %q lacks %q", line, want)
		}
	}
	if !strings.Contains(logs.String(), "acquisition.identity_anchored_to_isrc") {
		t.Errorf("expected acquisition.identity_anchored_to_isrc log kept, got:\n%s", logs.String())
	}
}

func TestResolve_SearchLengthOffByMoreThanFiveSecondsIsLoggedNotDoubtedWhenISRCAgrees(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 100
	q := drinkingQuery
	q.DurationSeconds = 106
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "remix-mbid", Duration: music.KnownTrackLength(100)}}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.MBID != "remix-mbid" {
		t.Errorf("MBID = %q, want the search MBID kept", identity.MBID)
	}
	assertMBIDs(t, identity.MBIDs, []string{"remix-mbid"})
	if identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: the ISRC registers the reference MBID, so 100s vs 106s is only logged")
	}
	out := logs.String()
	for _, want := range []string{"acquisition.catalog_length_conflict", "catalog_seconds=106", "reference_seconds=100"} {
		if !strings.Contains(out, want) {
			t.Errorf("log missing %q, got:\n%s", want, out)
		}
	}
}

func TestResolve_ISRCAnchoredAfterSearchFailureReferencesTheISRCRecording(t *testing.T) {
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "album-version", Duration: music.KnownTrackLength(237)}}}
	resolver := newResolver(t, failingSearcher{}, lookups{isrc: authority})

	identity, err := resolver.Resolve(t.Context(), drinkingQuery)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	assertMBIDs(t, identity.MBIDs, []string{"album-version"})
}

func TestResolve_AnotherVersionIsNotTheSavedSong(t *testing.T) {
	acoustic := music.RecordingIdentity{Title: "Take On Me (2017 Acoustic)", Artist: "a-ha", ISRC: "DEUM71724939", RecordingMBID: "acoustic-mbid"}
	studio := music.RecordingIdentity{Title: "Take on Me", Artist: "a-ha", ISRC: "USWB19901214", RecordingMBID: "studio-mbid"}
	takeOnMe := music.RecordingIdentity{Title: "Take on Me", Artist: "a-ha"}
	resolve := func(results ...music.RecordingIdentity) core.ResolvedRecording {
		t.Helper()
		identity, err := newResolver(t, stubSearcher{results: results}, lookups{}).Resolve(t.Context(), takeOnMe)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		return identity
	}

	if got := resolve(acoustic, studio); string(got.ISRC) != studio.ISRC || got.MBID != core.MBID(studio.RecordingMBID) {
		t.Fatalf("resolved %+v, want the studio recording", got)
	}
	if got := resolve(acoustic); got.MBID != "" || got.ISRC != "" {
		t.Fatalf("resolved %+v for a plain title, want no recording rather than the acoustic one", got)
	}
}

type stubRecordingLookup struct {
	facts map[string]core.RecordingFacts
	err   error
	asked []string
}

func (s *stubRecordingLookup) RecordingByMBID(_ context.Context, mbid core.MBID) (core.RecordingFacts, bool, error) {
	s.asked = append(s.asked, string(mbid))
	facts, found := s.facts[string(mbid)]
	return facts, found, s.err
}

const (
	cureStudioMBID = "2b2af12b-48f1-444e-8591-cacb9f88f02a"
	cureLiveMBID   = "95ccd64c-5b38-43e0-827d-bb14b271372a"
)

var (
	cureStudioFacts = core.RecordingFacts{
		MBID: cureStudioMBID, Title: "Boys Don\u2019t Cry", Artists: []string{"The Cure"}, Duration: music.KnownTrackLength(157.306),
	}
	cureLiveFacts = core.RecordingFacts{
		MBID: cureLiveMBID, Title: "Boys Don\u2019t Cry", Artists: []string{"The Cure"}, Duration: music.KnownTrackLength(187),
		Disambiguation: "live, 1991-03-03: The Limehouse, London, UK",
	}
	pinnedCureQuery = music.RecordingIdentity{Title: "Boys Don't Cry", Artist: "The Cure", DurationSeconds: 157.07, RecordingMBID: cureStudioMBID}
)

func searchRanking(mbid string, duration float64, sources ...core.ProviderRef) stubSearcher {
	refs := make([]music.ProviderRef, len(sources))
	for i, src := range sources {
		refs[i] = music.ProviderRef{Provider: string(src.Provider), ExternalID: string(src.ExternalID), URL: src.URL}
	}
	return stubSearcher{results: []music.RecordingIdentity{{
		Title: "Boys Don't Cry", Artist: "The Cure",
		RecordingMBID: mbid, DurationSeconds: duration, Sources: refs,
	}}}
}

func cureLookup() *stubRecordingLookup {
	return &stubRecordingLookup{facts: map[string]core.RecordingFacts{
		cureStudioMBID: cureStudioFacts, cureLiveMBID: cureLiveFacts,
	}}
}

func TestResolve_TheCatalogPinIsTheIdentity(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	liveSource := core.ProviderRef{Provider: youtube.Provider, ExternalID: "live-video"}
	resolver := newResolver(t, searchRanking(cureLiveMBID, 187, liveSource), lookups{recording: cureLookup()})

	identity, err := resolver.Resolve(t.Context(), pinnedCureQuery)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	if identity.MBID != cureStudioMBID || !slices.Equal(identity.MBIDs, []core.MBID{cureStudioMBID}) {
		t.Errorf("identity MBID %q MBIDs %v, want the pinned studio recording alone", identity.MBID, identity.MBIDs)
	}
	if identity.Duration != music.KnownTrackLength(157.306) || identity.ReferenceDoubted {
		t.Errorf("duration %v doubted %v, want the pinned length and a trusted reference", identity.Duration, identity.ReferenceDoubted)
	}
	if _, adopted := identity.SourceFor(youtube.Provider); adopted {
		t.Error("the live recording's youtube source must not follow a rejected search pick")
	}
	for _, want := range []string{"acquisition.identity_pin_disagrees", "pinned_mbid=" + cureStudioMBID, "search_mbid=" + cureLiveMBID} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log lacks %q:\n%s", want, logs.String())
		}
	}
}

func TestResolve_PinnedIdentityHoldsWhateverTheTextSearchDoes(t *testing.T) {
	tests := []struct {
		name     string
		searcher ports.RecordingSearch
	}{
		{"search finds nothing", stubSearcher{}},
		{"search fails", failingSearcher{}},
		{"search is the explicit no-op", downloadtest.SilentRecordingSearch()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := newResolver(t, tt.searcher, lookups{recording: cureLookup()})

			identity, err := resolver.Resolve(t.Context(), pinnedCureQuery)

			if err != nil || identity.MBID != cureStudioMBID || identity.Duration != music.KnownTrackLength(157.306) {
				t.Errorf("identity %+v, err %v; want the pinned recording and its length", identity, err)
			}
		})
	}
}

func TestResolve_SearchAgreeingWithThePinKeepsItsSourcesAndLogsNoDisagreement(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	studioSource := core.ProviderRef{Provider: youtube.Provider, ExternalID: "studio-video"}
	resolver := newResolver(t, searchRanking(cureStudioMBID, 157, studioSource), lookups{recording: cureLookup()})

	identity, _ := resolver.Resolve(t.Context(), pinnedCureQuery)

	if got, ok := identity.SourceFor(youtube.Provider); !ok || got.ExternalID != "studio-video" {
		t.Errorf("youtube source = %+v, %v; want the agreeing search's video", got, ok)
	}
	if strings.Contains(logs.String(), "identity_pin_disagrees") {
		t.Errorf("agreeing search logged a disagreement:\n%s", logs.String())
	}
}

func TestResolve_PinnedRecordingWithOneISRCAnchorsTheReferenceSet(t *testing.T) {
	facts := cureStudioFacts
	facts.ISRCs = []core.ISRC{"GBAAA8000001"}
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{
		{MBID: "greatest-hits-sibling", Duration: music.KnownTrackLength(157)}, {MBID: cureStudioMBID, Duration: music.KnownTrackLength(157)},
	}}
	lookup := &stubRecordingLookup{facts: map[string]core.RecordingFacts{cureStudioMBID: facts}}
	resolver := newResolver(t, searchRanking(cureLiveMBID, 187), lookups{recording: lookup, isrc: authority})

	identity, _ := resolver.Resolve(t.Context(), pinnedCureQuery)

	if identity.ISRC != "GBAAA8000001" {
		t.Errorf("ISRC = %q, want the pinned recording's only ISRC", identity.ISRC)
	}
	if want := []core.MBID{cureStudioMBID, "greatest-hits-sibling"}; !slices.Equal(identity.MBIDs, want) {
		t.Errorf("MBIDs = %v, want the pin first then its ISRC siblings %v", identity.MBIDs, want)
	}
}

func TestResolve_PinnedRecordingWithSeveralISRCsLeavesTheISRCEmpty(t *testing.T) {
	facts := cureStudioFacts
	facts.ISRCs = []core.ISRC{"GBAAA8000001", "GBAAA8000002"}
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "other"}}}
	lookup := &stubRecordingLookup{facts: map[string]core.RecordingFacts{cureStudioMBID: facts}}
	resolver := newResolver(t, stubSearcher{}, lookups{recording: lookup, isrc: authority})

	identity, _ := resolver.Resolve(t.Context(), pinnedCureQuery)

	if identity.ISRC != "" || !slices.Equal(identity.MBIDs, []core.MBID{cureStudioMBID}) || authority.calls != 0 {
		t.Errorf("identity %+v isrc lookups %d; want no ISRC claimed and the pin alone", identity, authority.calls)
	}
}

func TestResolve_PinSurvivesAnUnknownOrUnreachablePinnedRecording(t *testing.T) {
	tests := []struct {
		name   string
		lookup ports.RecordingLookup
		logged string
	}{
		{"musicbrainz does not know the mbid", &stubRecordingLookup{}, "acquisition.pinned_recording_unknown"},
		{"musicbrainz fails", &stubRecordingLookup{err: errors.New("503")}, "acquisition.pinned_recording_lookup_failed"},
		{"no lookup wired", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := logging.CaptureText(t, slog.LevelDebug)
			resolver := newResolver(t, searchRanking(cureLiveMBID, 187), lookups{recording: tt.lookup})

			identity, err := resolver.Resolve(t.Context(), pinnedCureQuery)

			if err != nil || identity.MBID != cureStudioMBID || !slices.Equal(identity.MBIDs, []core.MBID{cureStudioMBID}) {
				t.Errorf("identity %+v, err %v; want the bare pin", identity, err)
			}
			if identity.Duration.Known() || identity.ReferenceDoubted {
				t.Errorf("duration %v doubted %v; the search's live length must not leak in", identity.Duration, identity.ReferenceDoubted)
			}
			if !strings.Contains(logs.String(), tt.logged) {
				t.Errorf("log lacks %q:\n%s", tt.logged, logs.String())
			}
		})
	}
}

func TestResolver_RecordingByMBIDServesTheWiredLookup(t *testing.T) {
	resolver := newResolver(t, downloadtest.SilentRecordingSearch(), lookups{recording: cureLookup()})

	facts, found, err := resolver.RecordingByMBID(t.Context(), cureLiveMBID)
	if err != nil || !found || facts.Disambiguation != cureLiveFacts.Disambiguation {
		t.Errorf("facts %+v found %v err %v; want the live recording's facts", facts, found, err)
	}
	if _, found, _ := newResolver(t, downloadtest.SilentRecordingSearch(), lookups{}).RecordingByMBID(t.Context(), cureLiveMBID); found {
		t.Error("a resolver without a lookup must report not found")
	}
}

func TestResolve_UnpinnedQueryNeverAsksTheRecordingLookup(t *testing.T) {
	lookup := cureLookup()
	resolver := newResolver(t, searchRanking(cureLiveMBID, 187), lookups{recording: lookup})
	query := pinnedCureQuery
	query.RecordingMBID = ""

	identity, _ := resolver.Resolve(t.Context(), query)

	if identity.MBID != cureLiveMBID || len(lookup.asked) != 0 {
		t.Errorf("identity %+v lookups %v; want the search pick and no lookup without a pin", identity, lookup.asked)
	}
}

func TestResolve_CatalogLengthConflictWithISRCRegisteredReferenceIsNotDoubted(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 197
	q := drinkingQuery
	q.DurationSeconds = 300
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "remix-mbid", Duration: music.KnownTrackLength(197)}}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: the ISRC registers the reference MBID")
	}
	if identity.MBID != "remix-mbid" || identity.Duration != music.KnownTrackLength(197) {
		t.Errorf("identity = %q/%vs, want remix-mbid/197s kept", identity.MBID, identity.Duration)
	}
	out := logs.String()
	for _, want := range []string{"acquisition.catalog_length_conflict", "catalog_seconds=300", "reference_seconds=197"} {
		if !strings.Contains(out, want) {
			t.Errorf("log missing %q, got:\n%s", want, out)
		}
	}
}

func TestResolve_CatalogLengthAgreeingWithISRCRegisteredReferenceLogsNoConflict(t *testing.T) {
	search := drinkingInLA()
	q := drinkingQuery
	q.DurationSeconds = 237
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "remix-mbid", Duration: music.KnownTrackLength(236)}}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	if _, err := resolver.Resolve(t.Context(), q); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if strings.Contains(logs.String(), "acquisition.catalog_length_conflict") {
		t.Errorf("unexpected conflict log:\n%s", logs.String())
	}
}

func TestResolve_CatalogLengthConflictWithOtherISRCRecordingsStillDoubts(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 197
	q := drinkingQuery
	q.DurationSeconds = 300
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "other-mbid", Duration: music.KnownTrackLength(300)}}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = false, want true: the ISRC registers other recordings only")
	}
	if strings.Contains(logs.String(), "acquisition.catalog_length_conflict") {
		t.Errorf("unexpected conflict log:\n%s", logs.String())
	}
}

func TestResolve_CatalogLengthConflictStillDoubtsWhenTheISRCLookupFails(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 197
	q := drinkingQuery
	q.DurationSeconds = 300
	authority := &stubISRCLookup{err: errors.New("503")}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = false, want true: a failed ISRC lookup leaves only the 300s vs 197s disagreement")
	}
	if strings.Contains(logs.String(), "acquisition.catalog_length_conflict") {
		t.Errorf("conflict log emitted without the ISRC registering the reference:\n%s", logs.String())
	}
}

func TestResolve_CatalogLengthConflictIsNotDoubtedWhenTheISRCRegistersTheReferenceAmongSeveral(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 197
	q := drinkingQuery
	q.DurationSeconds = 300
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{
		{MBID: "other-mbid", Duration: music.KnownTrackLength(300)},
		{MBID: "remix-mbid", Duration: music.KnownTrackLength(197)},
		{MBID: "third-mbid", Duration: music.KnownTrackLength(250)},
	}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: the ISRC registers the reference MBID, even among other recordings")
	}
	if identity.MBID != "remix-mbid" || identity.Duration != music.KnownTrackLength(197) {
		t.Errorf("identity = %q/%vs, want remix-mbid/197s kept, not the 300s recording nearest the catalog length", identity.MBID, identity.Duration)
	}
	var line string
	for _, l := range strings.Split(logs.String(), "\n") {
		if strings.Contains(l, "acquisition.catalog_length_conflict") {
			line = l
		}
	}
	for _, want := range []string{"isrc=CAA509814003", "mbid=remix-mbid", "catalog_seconds=300", "reference_seconds=197"} {
		if !strings.Contains(line, want) {
			t.Errorf("catalog_length_conflict log %q lacks %q", line, want)
		}
	}
}

func TestResolve_UnknownCatalogLengthWithISRCRegisteredReferenceLogsNoConflict(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 197
	q := drinkingQuery
	q.DurationSeconds = 0
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "remix-mbid", Duration: music.KnownTrackLength(197)}}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: an unknown catalog length cannot disagree")
	}
	if strings.Contains(logs.String(), "acquisition.catalog_length_conflict") {
		t.Errorf("conflict logged for an unknown catalog length:\n%s", logs.String())
	}
}

func TestResolve_UnknownReferenceLengthWithISRCRegisteredReferenceLogsNoConflict(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 0
	q := drinkingQuery
	q.DurationSeconds = 300
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "remix-mbid", Duration: music.TrackLength{}}}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: an unknown reference length cannot disagree")
	}
	if strings.Contains(logs.String(), "acquisition.catalog_length_conflict") {
		t.Errorf("conflict logged for an unknown reference length:\n%s", logs.String())
	}
}

func TestResolve_CatalogLengthExactlyFiveSecondsOffISRCRegisteredReferenceLogsNoConflict(t *testing.T) {
	search := drinkingInLA()
	search.results[0].DurationSeconds = 197
	q := drinkingQuery
	q.DurationSeconds = 202
	authority := &stubISRCLookup{recordings: []core.ISRCRecording{{MBID: "remix-mbid", Duration: music.KnownTrackLength(197)}}}
	resolver := newResolver(t, search, lookups{isrc: authority})
	logs := logging.CaptureText(t, slog.LevelDebug)

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.ReferenceDoubted {
		t.Error("ReferenceDoubted = true, want false: 5s off is within max(5s, 3%)")
	}
	if strings.Contains(logs.String(), "acquisition.catalog_length_conflict") {
		t.Errorf("conflict logged for lengths within tolerance:\n%s", logs.String())
	}
}

func TestResolve_PinnedReferenceIsNotDoubtedByAWrongCatalogLength(t *testing.T) {
	q := pinnedCureQuery
	q.DurationSeconds = 300
	resolver := newResolver(t, searchRanking(cureStudioMBID, 157), lookups{recording: cureLookup()})

	identity, err := resolver.Resolve(t.Context(), q)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if identity.MBID != cureStudioMBID || identity.ReferenceDoubted {
		t.Errorf("identity %q doubted %v, want the pinned recording, never doubted", identity.MBID, identity.ReferenceDoubted)
	}
}
