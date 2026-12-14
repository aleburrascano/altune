package downloadfromsearch_test

import (
	"altune/api/app/internal/adapters/downloadfromsearch"
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/search"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

const (
	unfoundISRC     = "CAA509814003"
	searchOnlyMBID  = "5d6efd30-23c6-4a9b-85af-706ea2df9022"
	unfoundTitle    = "Drinking in L.A."
	unfoundArtist   = "Bran Van 3000"
	isrcLookup      = "RecordingsByISRC " + unfoundISRC
	rerecordingSeed = "RecordingDetail " + searchOnlyMBID
	catalogPin      = "b1a9c0e9-d987-4042-ae91-78d6a3267d69"
	pinLookup       = "RecordingByMBID " + catalogPin
)

type countingProvider struct {
	searchtest.FakeProvider
	searches atomic.Int32
}

func (p *countingProvider) Search(ctx context.Context, query string, kinds map[search.ResultKind]bool) ([]search.SearchResult, error) {
	p.searches.Add(1)
	return errtest.SurfaceValue(p.FakeProvider.Search(ctx, query, kinds))
}

func searchFinding(t *testing.T, p *countingProvider) *search.SearchService {
	t.Helper()
	p.Provider = searchtest.ProviderDeezer
	p.Results = []search.SearchResult{searchtest.NewResult(
		search.ResultKindTrack,
		unfoundTitle,
		searchtest.WithSubtitle(unfoundArtist),
		searchtest.WithISRCCode(unfoundISRC),
		searchtest.WithRecordingMBID(searchOnlyMBID),
		searchtest.WithSources([]searchtest.ProviderLink{{Provider: searchtest.ProviderDeezer, ExternalID: "unfound-1"}}),
	)}
	return searchtest.NewSearchService(t, searchtest.NewTracker(t), []searchtest.SearchProvider{p}, searchtest.NewCircuitBreaker(clock.Now))
}

type musicBrainzLog struct {
	mu    sync.Mutex
	calls []string
}

func (m *musicBrainzLog) record(call string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, call)
}

func (m *musicBrainzLog) asked() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.calls)
}

func (m *musicBrainzLog) RecordingsByISRC(_ context.Context, isrc string) ([]search.ISRCRecording, error) {
	m.record("RecordingsByISRC " + isrc)
	return nil, nil
}

func (m *musicBrainzLog) RecordingByMBID(_ context.Context, mbid string) (search.MusicBrainzRecording, bool, error) {
	m.record("RecordingByMBID " + mbid)
	return search.MusicBrainzRecording{}, false, nil
}

func (m *musicBrainzLog) WorkRecordings(_ context.Context, mbid string) ([]search.MusicBrainzWorkRecording, error) {
	m.record("WorkRecordings " + mbid)
	return nil, nil
}

func (m *musicBrainzLog) RecordingDetail(_ context.Context, mbid string) (search.MusicBrainzRecordingDetail, bool, error) {
	m.record("RecordingDetail " + mbid)
	return search.MusicBrainzRecordingDetail{}, false, nil
}

func acquireUnfoundTrack(t *testing.T, disc *search.Module, catalogMBID *download.MBID) {
	t.Helper()
	isrc := unfoundISRC
	track := download.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
		Title: unfoundTitle, Artist: unfoundArtist, ISRC: &isrc, CatalogMBID: catalogMBID, Status: music.AcquisitionPending,
	}
	ledger := downloadtest.NewLedger(downloadtest.LedgerTrack{TrackSnapshot: track})
	recording, err := downloadfromsearch.RecordingOptions(disc)
	if err != nil {
		t.Fatalf("RecordingOptions: %v", err)
	}
	_ = downloadtest.AcquireWithNoSource(t.Context(), ledger,
		downloadtest.RecordingPorts{Lookup: recording.Lookup, Rerecordings: recording.Rerecordings, Resolver: recording.Resolver},
		track.UserId, track.ID)

	got, err := ledger.Get(t.Context(), track.ID, track.UserId)
	if err != nil || got == nil || got.Status != music.AcquisitionFailed {
		t.Fatalf("after a run with no audio source the track is %+v, %v; want it failed", got, err)
	}
}

func TestRecordingOptions_WithSearchAndMusicBrainzTheRunAnchorsTheISRCAndLooksForARerecordingOfTheSearchHit(t *testing.T) {
	provider := &countingProvider{}
	musicBrainz := &musicBrainzLog{}

	acquireUnfoundTrack(t, &search.Module{Search: searchFinding(t, provider), Recordings: musicBrainz}, nil)

	if provider.searches.Load() == 0 {
		t.Error("discovery search was never asked, want the resolver to search for the track")
	}
	asked := musicBrainz.asked()
	if !slices.Contains(asked, isrcLookup) {
		t.Errorf("MusicBrainz was asked %q, want the ISRC authority asked for %s", asked, unfoundISRC)
	}
	if !slices.Contains(asked, rerecordingSeed) {
		t.Errorf("MusicBrainz was asked %q, want the rerecording finder to start from the search hit's %s", asked, searchOnlyMBID)
	}
}

func TestRecordingOptions_WithSearchAndMusicBrainzTheResolverLooksUpTheCatalogPin(t *testing.T) {
	musicBrainz := &musicBrainzLog{}
	pin := download.MBID(catalogPin)

	acquireUnfoundTrack(t, &search.Module{Search: searchFinding(t, &countingProvider{}), Recordings: musicBrainz}, &pin)

	if asked := musicBrainz.asked(); !slices.Contains(asked, pinLookup) {
		t.Errorf("MusicBrainz was asked %q, want the resolver's recording lookup asked for the catalog pin %s", asked, catalogPin)
	}
}

func TestRecordingOptions_WithSearchAloneTheRunStillResolvesThroughSearch(t *testing.T) {
	provider := &countingProvider{}

	acquireUnfoundTrack(t, &search.Module{Search: searchFinding(t, provider)}, nil)

	if provider.searches.Load() == 0 {
		t.Error("discovery search was never asked, want the resolver wired without MusicBrainz")
	}
}

func TestRecordingOptions_WithoutSearchMusicBrainzIsNeverAsked(t *testing.T) {
	musicBrainz := &musicBrainzLog{}

	acquireUnfoundTrack(t, &search.Module{Recordings: musicBrainz}, nil)

	if asked := musicBrainz.asked(); len(asked) != 0 {
		t.Errorf("MusicBrainz was asked %q, want nothing: without discovery search there are no recording options", asked)
	}
}
