package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	relatedDeadline   = 2 * time.Second
	itemsPerGroup     = 10
	providerLookupCap = 5
)

type fakeRelationshipQuerier struct {
	albumResults []ports.RelatedTrackMatch
	err          error
}

func (f *fakeRelationshipQuerier) FindRelatedByAlbumArtist(_ context.Context, _ ids.UserId, _, _ string, _ int) ([]ports.RelatedTrackMatch, error) {
	return f.albumResults, f.err
}

type fakeAlbumProvider struct {
	tracks []core.SearchResult
	err    error
}

func (f *fakeAlbumProvider) GetAlbumTracks(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
	return f.tracks, f.err
}

type fakeArtistProvider struct {
	albums []core.SearchResult
	err    error
}

func (f *fakeArtistProvider) GetArtistTopTracks(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
	return nil, nil
}

func (f *fakeArtistProvider) GetArtistAlbums(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
	return f.albums, f.err
}

func TestFindRelated_NoOrganicResultsReturnsNil(t *testing.T) {
	svc := searchtest.NewFindRelated(t)
	got := svc.Execute(t.Context(), memory.NewUser(), nil)
	if got != nil {
		t.Errorf("expected nil for empty organic, got %d groups", len(got))
	}
}

func TestFindRelated_TrackWithAlbumTriggersLibraryLookup(t *testing.T) {
	artURL := "https://example.com/art.jpg"
	querier := &fakeRelationshipQuerier{
		albumResults: []ports.RelatedTrackMatch{
			{Title: "Sibling Track", Artist: "Same Artist", Album: "The Album", ArtworkURL: &artURL},
		},
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier))

	organic := []core.SearchResult{
		func() core.SearchResult {
			r := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Same Artist",
				memory.WithExtras(core.Extras{Album: "The Album"}))
			r.Album = "The Album"
			return r
		}(),
	}

	got := svc.Execute(t.Context(), memory.NewUser(), organic)

	if len(got) == 0 {
		t.Fatal("expected at least 1 related group")
	}
	g := relatedGroupFor(t, got, "library_matches")
	if len(g.Items) == 0 {
		t.Error("library_matches group has no items")
	}
	if g.RelatedTo != "Main Track" {
		t.Errorf("RelatedTo = %q, want %q", g.RelatedTo, "Main Track")
	}
}

func relatedGroupFor(t *testing.T, groups []core.RelatedGroup, relationship core.RelationshipKind) core.RelatedGroup {
	t.Helper()
	for _, g := range groups {
		if g.Relationship == relationship {
			return g
		}
	}
	t.Fatalf("expected a %s group", relationship)
	return core.RelatedGroup{}
}

func TestFindRelated_LibraryArtworkOnlyKeepsHTTPS(t *testing.T) {
	cases := map[string]string{
		"https://example.com/art.jpg": "https://example.com/art.jpg",
		"http://example.com/art.jpg":  "",
		"javascript:alert(1)":         "",
	}
	for artwork, want := range cases {
		t.Run(artwork, func(t *testing.T) {
			art := artwork
			querier := &fakeRelationshipQuerier{
				albumResults: []ports.RelatedTrackMatch{
					{Title: "Sibling Track", Artist: "Same Artist", Album: "The Album", ArtworkURL: &art},
				},
			}
			svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier))
			main := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Same Artist")
			main.Album = "The Album"

			got := svc.Execute(t.Context(), memory.NewUser(), []core.SearchResult{main})

			g := relatedGroupFor(t, got, "library_matches")
			if len(g.Items) != 1 || g.Items[0].ImageURL != want {
				t.Fatalf("items = %+v, want one item with ImageURL %q", g.Items, want)
			}
		})
	}
}

func TestFindRelated_TrackWithDeezerAlbumIDTriggersAlbumTracks(t *testing.T) {
	albumProvider := &fakeAlbumProvider{
		tracks: []core.SearchResult{
			memory.TrackResult(core.ProviderDeezer, "t1", "Track 1", "Artist"),
			memory.TrackResult(core.ProviderDeezer, "t2", "Track 2", "Artist"),
		},
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(albumProvider))

	mainTrack := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Artist")
	mainTrack.DeezerAlbumID = "12345"
	organic := []core.SearchResult{mainTrack}

	got := svc.Execute(t.Context(), memory.NewUser(), organic)

	if g := relatedGroupFor(t, got, "album_tracks"); len(g.Items) != 2 {
		t.Errorf("expected 2 album tracks, got %d", len(g.Items))
	}
}

func TestFindRelated_ArtistTriggersArtistAlbums(t *testing.T) {
	artistProvider := &fakeArtistProvider{
		albums: []core.SearchResult{
			memory.AlbumResult(core.ProviderDeezer, "a1", "Album 1", "Artist"),
			memory.AlbumResult(core.ProviderDeezer, "a2", "Album 2", "Artist"),
		},
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedArtistAlbums(artistProvider))

	organic := []core.SearchResult{
		memory.ArtistResult(core.ProviderDeezer, "dz-1", "Artist"),
	}

	got := svc.Execute(t.Context(), memory.NewUser(), organic)

	if g := relatedGroupFor(t, got, "artist_albums"); len(g.Items) != 2 {
		t.Errorf("expected 2 artist albums, got %d", len(g.Items))
	}
}

func TestFindRelated_DedupAgainstOrganic(t *testing.T) {
	albumProvider := &fakeAlbumProvider{
		tracks: []core.SearchResult{
			memory.TrackResult(core.ProviderDeezer, "t1", "Main Track", "Artist"),
			memory.TrackResult(core.ProviderDeezer, "t2", "Other Track", "Artist"),
		},
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(albumProvider))

	mainTrack := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Artist")
	mainTrack.DeezerAlbumID = "12345"
	organic := []core.SearchResult{mainTrack}

	got := svc.Execute(t.Context(), memory.NewUser(), organic)

	for _, g := range got {
		for _, item := range g.Items {
			if music.NormalizeForMatch(item.Title) == music.NormalizeForMatch("Main Track") &&
				music.NormalizeForMatch(item.Subtitle) == music.NormalizeForMatch("Artist") {
				t.Error("organic result should be deduped from related items")
			}
		}
	}
}

func TestFindRelated_ProviderCallCap(t *testing.T) {
	var callCount atomic.Int64
	albumProvider := &fakeAlbumProvider{
		tracks: []core.SearchResult{
			memory.TrackResult(core.ProviderDeezer, "t1", "Track", "Artist"),
		},
	}

	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(&countingAlbumProvider{inner: albumProvider, count: &callCount}))

	var organic []core.SearchResult
	for i := 0; i < 5; i++ {
		r := memory.TrackResult(core.ProviderDeezer, fmt.Sprintf("d%d", i), fmt.Sprintf("Track %d", i), "Artist")
		r.DeezerAlbumID = core.DeezerAlbumID(fmt.Sprintf("%d", 100+i))
		organic = append(organic, r)
	}

	svc.Execute(t.Context(), memory.NewUser(), organic)

	if got := callCount.Load(); got > int64(providerLookupCap) {
		t.Errorf("expected at most %d provider calls, got %d", providerLookupCap, got)
	}
}

type countingAlbumProvider struct {
	inner ports.AlbumContentProvider
	count *atomic.Int64
}

func (c *countingAlbumProvider) GetAlbumTracks(ctx context.Context, p core.Provider, id string) ([]core.SearchResult, error) {
	c.count.Add(1)
	return c.inner.GetAlbumTracks(ctx, p, id)
}

func TestFindRelated_TimeoutReturnsPartialResults(t *testing.T) {
	slowProvider := &fakeAlbumProvider{
		tracks: []core.SearchResult{
			memory.TrackResult(core.ProviderDeezer, "t1", "Slow Track", "Artist"),
		},
	}

	ctx, cancel := context.WithDeadline(t.Context(), clock.Now().Add(-time.Second))
	defer cancel()

	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(slowProvider))
	slowTrack := memory.TrackResult(core.ProviderDeezer, "1", "Track", "Artist")
	slowTrack.DeezerAlbumID = "123"
	organic := []core.SearchResult{slowTrack}

	got := svc.Execute(ctx, memory.NewUser(), organic)
	_ = got
}

type scriptedQuerier struct {
	calls   atomic.Int32
	matches func(album string) ([]ports.RelatedTrackMatch, error)
	sawCtx  func(ctx context.Context)
}

func (q *scriptedQuerier) FindRelatedByAlbumArtist(ctx context.Context, _ ids.UserId, album, _ string, _ int) ([]ports.RelatedTrackMatch, error) {
	q.calls.Add(1)
	if q.sawCtx != nil {
		q.sawCtx(ctx)
	}
	return q.matches(album)
}

type scriptedAlbumProvider struct {
	calls  atomic.Int32
	tracks func(albumID string) ([]core.SearchResult, error)
}

func (p *scriptedAlbumProvider) GetAlbumTracks(_ context.Context, _ core.Provider, albumID string) ([]core.SearchResult, error) {
	p.calls.Add(1)
	return p.tracks(albumID)
}

type scriptedArtistProvider struct {
	calls  atomic.Int32
	albums func(artistID string) ([]core.SearchResult, error)
}

func (p *scriptedArtistProvider) GetArtistTopTracks(context.Context, core.Provider, string) ([]core.SearchResult, error) {
	return nil, nil
}

func (p *scriptedArtistProvider) GetArtistAlbums(_ context.Context, _ core.Provider, artistID string) ([]core.SearchResult, error) {
	p.calls.Add(1)
	return p.albums(artistID)
}

func manyResults(prefix string, n int) []core.SearchResult {
	out := make([]core.SearchResult, 0, n)
	for i := range n {
		out = append(out, memory.TrackResult(core.ProviderDeezer, fmt.Sprintf("%s-%d", prefix, i),
			fmt.Sprintf("%s item %d", prefix, i), prefix+" artist"))
	}
	return out
}

func groupsByKind(groups []core.RelatedGroup) map[core.RelationshipKind][]core.RelatedGroup {
	out := map[core.RelationshipKind][]core.RelatedGroup{}
	for _, g := range groups {
		out[g.Relationship] = append(out[g.Relationship], g)
	}
	return out
}

func trackWithAlbum(i int) core.SearchResult {
	r := memory.TrackResult(core.ProviderDeezer, fmt.Sprintf("org-%d", i), fmt.Sprintf("Organic %d", i), "Organic Artist")
	r.Album = fmt.Sprintf("Album %d", i)
	r.DeezerAlbumID = core.DeezerAlbumID(fmt.Sprintf("dz-album-%d", i))
	return r
}

func TestFindRelatedDispatch_ProviderGroupsTruncatedLibraryGroupsNot(t *testing.T) {
	querier := &scriptedQuerier{matches: func(string) ([]ports.RelatedTrackMatch, error) {
		m := make([]ports.RelatedTrackMatch, 0, itemsPerGroup+3)
		for i := range itemsPerGroup + 3 {
			m = append(m, ports.RelatedTrackMatch{Title: fmt.Sprintf("Lib %d", i), Artist: "Lib Artist"})
		}
		return m, nil
	}}
	albums := &scriptedAlbumProvider{tracks: func(string) ([]core.SearchResult, error) {
		return manyResults("albumtrack", itemsPerGroup+5), nil
	}}
	artists := &scriptedArtistProvider{albums: func(string) ([]core.SearchResult, error) {
		return manyResults("artistalbum", itemsPerGroup+5), nil
	}}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier), searchtest.RelatedAlbumTracks(albums), searchtest.RelatedArtistAlbums(artists))

	organic := []core.SearchResult{
		trackWithAlbum(0),
		memory.ArtistResult(core.ProviderDeezer, "dz-artist", "Organic Artist Name"),
	}
	byKind := groupsByKind(svc.Execute(t.Context(), memory.NewUser(), organic))

	assertGroup := func(kind core.RelationshipKind, relatedTo string, wantItems int) {
		t.Helper()
		gs := byKind[kind]
		if len(gs) != 1 {
			t.Fatalf("%s: got %d groups, want 1", kind, len(gs))
		}
		if gs[0].RelatedTo != relatedTo {
			t.Errorf("%s: RelatedTo = %q, want %q", kind, gs[0].RelatedTo, relatedTo)
		}
		if len(gs[0].Items) != wantItems {
			t.Errorf("%s: got %d items, want %d", kind, len(gs[0].Items), wantItems)
		}
	}
	assertGroup(core.RelationshipLibraryMatches, "Organic 0", itemsPerGroup+3)
	assertGroup(core.RelationshipAlbumTracks, "Organic 0", itemsPerGroup)
	assertGroup(core.RelationshipArtistAlbums, "Organic Artist Name", itemsPerGroup)
}

func TestFindRelatedDispatch_LibraryLookupsNotCountedAgainstProviderBudget(t *testing.T) {
	querier := &scriptedQuerier{matches: func(album string) ([]ports.RelatedTrackMatch, error) {
		return []ports.RelatedTrackMatch{{Title: "Lib " + album, Artist: "Lib Artist"}}, nil
	}}
	albums := &scriptedAlbumProvider{tracks: func(id string) ([]core.SearchResult, error) {
		return manyResults(id, 1), nil
	}}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier), searchtest.RelatedAlbumTracks(albums))

	organic := make([]core.SearchResult, 0, shell.RelatedTopN+2)
	for i := range shell.RelatedTopN + 2 {
		organic = append(organic, trackWithAlbum(i))
	}
	byKind := groupsByKind(svc.Execute(t.Context(), memory.NewUser(), organic))

	if got := querier.calls.Load(); got != int32(shell.RelatedTopN) {
		t.Errorf("library lookups = %d, want %d", got, shell.RelatedTopN)
	}
	if got := albums.calls.Load(); got != int32(providerLookupCap) {
		t.Errorf("album-tracks lookups = %d, want %d", got, providerLookupCap)
	}
	if got := len(byKind[core.RelationshipLibraryMatches]); got != shell.RelatedTopN {
		t.Errorf("library groups = %d, want %d", got, shell.RelatedTopN)
	}
	if got := len(byKind[core.RelationshipAlbumTracks]); got != providerLookupCap {
		t.Errorf("album-tracks groups = %d, want %d", got, providerLookupCap)
	}
}

func TestFindRelatedDispatch_OneFailingLookupDropsOnlyItsGroup(t *testing.T) {
	querier := &scriptedQuerier{matches: func(string) ([]ports.RelatedTrackMatch, error) {
		return nil, errors.New("db down")
	}}
	albums := &scriptedAlbumProvider{tracks: func(id string) ([]core.SearchResult, error) {
		if id == "dz-album-1" {
			return nil, errors.New("deezer 500")
		}
		return manyResults(id, 2), nil
	}}
	artists := &scriptedArtistProvider{albums: func(string) ([]core.SearchResult, error) {
		return nil, nil
	}}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier), searchtest.RelatedAlbumTracks(albums), searchtest.RelatedArtistAlbums(artists))

	organic := []core.SearchResult{
		trackWithAlbum(0),
		trackWithAlbum(1),
		memory.ArtistResult(core.ProviderDeezer, "dz-artist", "Some Artist"),
	}
	got := svc.Execute(t.Context(), memory.NewUser(), organic)

	if len(got) != 1 {
		t.Fatalf("got %d groups, want 1: %+v", len(got), got)
	}
	if got[0].Relationship != core.RelationshipAlbumTracks || got[0].RelatedTo != "Organic 0" {
		t.Errorf("got %s for %q, want album_tracks for %q", got[0].Relationship, got[0].RelatedTo, "Organic 0")
	}
}

func TestFindRelatedDispatch_PanicInOneLookupIsIsolated(t *testing.T) {
	querier := &scriptedQuerier{matches: func(string) ([]ports.RelatedTrackMatch, error) {
		panic("querier exploded")
	}}
	albums := &scriptedAlbumProvider{tracks: func(string) ([]core.SearchResult, error) {
		panic("album provider exploded")
	}}
	artists := &scriptedArtistProvider{albums: func(id string) ([]core.SearchResult, error) {
		return manyResults(id, 1), nil
	}}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier), searchtest.RelatedAlbumTracks(albums), searchtest.RelatedArtistAlbums(artists))

	organic := []core.SearchResult{
		trackWithAlbum(0),
		memory.ArtistResult(core.ProviderDeezer, "dz-artist", "Some Artist"),
	}
	got := svc.Execute(t.Context(), memory.NewUser(), organic)

	if len(got) != 1 || got[0].Relationship != core.RelationshipArtistAlbums {
		t.Fatalf("want only the artist_albums group, got %+v", got)
	}
}

func TestFindRelatedDispatch_LookupsReceiveBoundedCallerContext(t *testing.T) {
	type ctxKey struct{}
	var (
		mu       sync.Mutex
		deadline time.Time
		hadDL    bool
		value    any
		err      error
	)
	querier := &scriptedQuerier{
		matches: func(string) ([]ports.RelatedTrackMatch, error) { return nil, nil },
		sawCtx: func(ctx context.Context) {
			mu.Lock()
			defer mu.Unlock()
			deadline, hadDL = ctx.Deadline()
			value = ctx.Value(ctxKey{})
			err = ctx.Err()
		},
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier))

	parent := context.WithValue(t.Context(), ctxKey{}, "marker")
	start := clock.Now()
	svc.Execute(parent, memory.NewUser(), []core.SearchResult{trackWithAlbum(0)})

	if querier.calls.Load() != 1 {
		t.Fatalf("library lookups = %d, want 1", querier.calls.Load())
	}
	if !hadDL || deadline.After(start.Add(relatedDeadline+time.Second)) {
		t.Errorf("lookup ctx deadline = %v (set=%v), want within %v of start", deadline, hadDL, relatedDeadline)
	}
	if value != "marker" {
		t.Errorf("lookup ctx lost caller values: got %v", value)
	}
	if err != nil {
		t.Errorf("lookup ctx already done: %v", err)
	}

	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	svc.Execute(cancelled, memory.NewUser(), []core.SearchResult{trackWithAlbum(0)})
	mu.Lock()
	defer mu.Unlock()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled caller: lookup ctx err = %v, want context.Canceled", err)
	}
}

type panickingQuerier struct{}

func (panickingQuerier) FindRelatedByAlbumArtist(context.Context, ids.UserId, string, string, int) ([]ports.RelatedTrackMatch, error) {
	panic("querier exploded")
}

type panickingAlbumProvider struct{}

func (panickingAlbumProvider) GetAlbumTracks(context.Context, core.Provider, string) ([]core.SearchResult, error) {
	panic("album provider exploded")
}

type panickingArtistProvider struct{}

func (panickingArtistProvider) GetArtistTopTracks(context.Context, core.Provider, string) ([]core.SearchResult, error) {
	panic("artist provider exploded")
}

func (panickingArtistProvider) GetArtistAlbums(context.Context, core.Provider, string) ([]core.SearchResult, error) {
	panic("artist provider exploded")
}

func TestFindRelated_PanickingDependenciesAreContained(t *testing.T) {
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(panickingQuerier{}), searchtest.RelatedAlbumTracks(panickingAlbumProvider{}), searchtest.RelatedArtistAlbums(panickingArtistProvider{}))

	mainTrack := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Artist")
	mainTrack.Album = "Some Album"
	mainTrack.DeezerAlbumID = "12345"
	organic := []core.SearchResult{
		mainTrack,
		memory.ArtistResult(core.ProviderDeezer, "dz-1", "Artist"),
	}

	if got := svc.Execute(t.Context(), memory.NewUser(), organic); len(got) != 0 {
		t.Errorf("groups = %+v, want none when every lookup panics", got)
	}
}

func TestFindRelated_EachPanickingLookupIsLoggedUnderItsOwnEvent(t *testing.T) {
	ring := logging.CaptureRing(t, "error")
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(panickingQuerier{}), searchtest.RelatedAlbumTracks(panickingAlbumProvider{}), searchtest.RelatedArtistAlbums(panickingArtistProvider{}))
	mainTrack := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Artist")
	mainTrack.Album = "Some Album"
	mainTrack.DeezerAlbumID = "12345"
	organic := []core.SearchResult{mainTrack, memory.ArtistResult(core.ProviderDeezer, "dz-1", "Artist")}

	svc.Execute(t.Context(), memory.NewUser(), organic)

	seen := map[string]int{}
	for _, r := range ring.Snapshot() {
		seen[r.Message]++
	}
	for _, event := range []string{"related.library_lookup_panic", "related.album_tracks_panic", "related.artist_albums_panic"} {
		if seen[event] != 1 {
			t.Errorf("%q records = %d, want 1: each lookup keeps its own panic event", event, seen[event])
		}
	}
}

func TestFindRelated_PanicInOneLookupKeepsTheOthers(t *testing.T) {
	artistProvider := &fakeArtistProvider{albums: []core.SearchResult{
		memory.AlbumResult(core.ProviderDeezer, "a1", "Album 1", "Artist"),
	}}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(panickingAlbumProvider{}), searchtest.RelatedArtistAlbums(artistProvider))

	mainTrack := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Artist")
	mainTrack.DeezerAlbumID = "12345"
	organic := []core.SearchResult{
		mainTrack,
		memory.ArtistResult(core.ProviderDeezer, "dz-1", "Artist"),
	}

	got := svc.Execute(t.Context(), memory.NewUser(), organic)
	if len(got) != 1 || got[0].Relationship != core.RelationshipArtistAlbums {
		t.Errorf("groups = %+v, want only the artist_albums group", got)
	}
}

func TestFindRelated_PartialArtistAlbumsStillYieldsGroup(t *testing.T) {
	artistProvider := &fakeArtistProvider{
		albums: []core.SearchResult{memory.AlbumResult(core.ProviderDeezer, "a1", "Album 1", "Artist")},
		err:    &core.PartialResultError{Page: 2, Err: errors.New("deezer 500")},
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedArtistAlbums(artistProvider))

	got := svc.Execute(t.Context(), memory.NewUser(), []core.SearchResult{
		memory.ArtistResult(core.ProviderDeezer, "dz-1", "Artist"),
	})

	if len(got) != 1 || got[0].Relationship != "artist_albums" || len(got[0].Items) != 1 {
		t.Errorf("groups = %+v, want one artist_albums group with the partial album", got)
	}
}

type breakerProbeAlbumProvider struct {
	calls atomic.Int32
	err   error
}

func (c *breakerProbeAlbumProvider) GetAlbumTracks(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
	c.calls.Add(1)
	return nil, c.err
}

func relatedAlbumTrackQuery() []core.SearchResult {
	track := memory.TrackResult(core.ProviderDeezer, "1", "Main Track", "Artist")
	track.DeezerAlbumID = "12345"
	return []core.SearchResult{track}
}

func TestFindRelated_OpenDeezerBreakerSkipsProviderCall(t *testing.T) {
	cb := shell.NewCircuitBreaker(clock.Now)
	for range shell.FailureThreshold {
		cb.RecordFailure(t.Context(), core.ProviderDeezer, shell.Admission{})
	}
	provider := &breakerProbeAlbumProvider{}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(provider), searchtest.RelatedBreaker(cb))

	got := svc.Execute(t.Context(), memory.NewUser(), relatedAlbumTrackQuery())

	if provider.calls.Load() != 0 || len(got) != 0 {
		t.Errorf("provider calls = %d, groups = %d; want 0, 0", provider.calls.Load(), len(got))
	}
}

func TestFindRelated_DeezerFailureRecordsOnSharedBreaker(t *testing.T) {
	cb := shell.NewCircuitBreaker(clock.Now)
	provider := &breakerProbeAlbumProvider{err: context.DeadlineExceeded}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(provider), searchtest.RelatedBreaker(cb))

	for range shell.FailureThreshold {
		svc.Execute(t.Context(), memory.NewUser(), relatedAlbumTrackQuery())
	}
	svc.Execute(t.Context(), memory.NewUser(), relatedAlbumTrackQuery())

	if provider.calls.Load() != shell.FailureThreshold {
		t.Errorf("provider calls = %d, want %d then circuit open", provider.calls.Load(), shell.FailureThreshold)
	}
}

type libraryByArtist map[string][]ports.RelatedTrackMatch

func (l libraryByArtist) FindRelatedByAlbumArtist(_ context.Context, _ ids.UserId, _, artist string, _ int) ([]ports.RelatedTrackMatch, error) {
	return l[artist], nil
}

func TestFindRelated_SameAlbumNameOfAnotherArtistIsNotRelated(t *testing.T) {
	querier := libraryByArtist{
		"Queen": {{Title: "Bohemian Rhapsody", Artist: "Queen", Album: "Greatest Hits"}},
		"ABBA":  {{Title: "Dancing Queen", Artist: "ABBA", Album: "Greatest Hits"}},
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedLibrary(querier))
	user := memory.NewUser()
	hit := func(artist string) []core.SearchResult {
		r := memory.TrackResult(core.ProviderDeezer, "1", "Main", artist)
		r.Album = "Greatest Hits"
		return []core.SearchResult{r}
	}

	queen := svc.Execute(t.Context(), user, hit("Queen"))
	abba := svc.Execute(t.Context(), user, hit("ABBA"))

	if len(queen) != 1 || len(queen[0].Items) != 1 || queen[0].Items[0].Title != "Bohemian Rhapsody" {
		t.Errorf("Queen related = %+v, want only Bohemian Rhapsody", queen)
	}
	if len(abba) != 1 || len(abba[0].Items) != 1 || abba[0].Items[0].Title != "Dancing Queen" {
		t.Errorf("ABBA related = %+v, want only Dancing Queen (memo must not cross artists)", abba)
	}
}

func TestFindRelated_ACallerWritingToAServedGroupDoesNotChangeWhatTheMemoServesNext(t *testing.T) {
	var callCount atomic.Int64
	albumProvider := &countingAlbumProvider{
		inner: &fakeAlbumProvider{tracks: []core.SearchResult{
			memory.TrackResult(core.ProviderDeezer, "t1", "Sibling Track", "Artist"),
		}},
		count: &callCount,
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(albumProvider))
	user := memory.NewUser()

	first := svc.Execute(t.Context(), user, relatedAlbumTrackQuery())
	first[0].Items[0].Title = "scribbled on the first answer"
	second := svc.Execute(t.Context(), user, relatedAlbumTrackQuery())
	second[0].Items[0].Title = "scribbled on a memoized answer"
	third := svc.Execute(t.Context(), user, relatedAlbumTrackQuery())

	if got := callCount.Load(); got != 1 {
		t.Fatalf("provider calls = %d, want 1 (every repeat is memoized)", got)
	}
	if got := third[0].Items[0].Title; got != "Sibling Track" {
		t.Errorf("third answer title = %q, want %q: a caller's write must not reach the memo", got, "Sibling Track")
	}
}

func TestFindRelated_RepeatedQueryIsServedFromTheMemo(t *testing.T) {
	var callCount atomic.Int64
	albumProvider := &countingAlbumProvider{
		inner: &fakeAlbumProvider{tracks: []core.SearchResult{
			memory.TrackResult(core.ProviderDeezer, "t1", "Sibling Track", "Artist"),
		}},
		count: &callCount,
	}
	svc := searchtest.NewFindRelated(t, searchtest.RelatedAlbumTracks(albumProvider))

	first := svc.Execute(t.Context(), memory.NewUser(), relatedAlbumTrackQuery())
	second := svc.Execute(t.Context(), memory.NewUser(), relatedAlbumTrackQuery())

	if got := callCount.Load(); got != 1 {
		t.Errorf("provider calls = %d, want 1 (the second query is memoized)", got)
	}
	if len(second) != 1 || len(second[0].Items) != 1 || second[0].Items[0].Title != "Sibling Track" {
		t.Errorf("memoized groups = %+v, want the first query's groups %+v", second, first)
	}
}

func TestFindRelatedConstructors_RefuseAMissingCollaborator(t *testing.T) {
	breaker := shell.NewCircuitBreaker(clock.Now)
	cases := []struct {
		name    string
		missing string
		build   func() (shell.LookupSource, error)
	}{
		{"library without querier", "querier", func() (shell.LookupSource, error) { return shell.LibraryMatches(nil) }},
		{"album tracks without provider", "album provider", func() (shell.LookupSource, error) {
			return shell.AlbumTracksSource(nil, breaker)
		}},
		{"album tracks without breaker", "breaker", func() (shell.LookupSource, error) {
			return shell.AlbumTracksSource(&fakeAlbumProvider{}, nil)
		}},
		{"artist albums without provider", "artist provider", func() (shell.LookupSource, error) {
			return shell.ArtistAlbumsSource(nil, breaker)
		}},
		{"artist albums without breaker", "breaker", func() (shell.LookupSource, error) {
			return shell.ArtistAlbumsSource(&fakeArtistProvider{}, nil)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source, err := tc.build()
			if !errors.Is(err, core.ErrRelatedCollaboratorRequired) || source != nil || !strings.Contains(err.Error(), tc.missing) {
				t.Errorf("source = %v, err = %v; want nil and ErrCollaboratorRequired naming %q", source, err, tc.missing)
			}
		})
	}

	t.Run("service without a source entry", func(t *testing.T) {
		library, err := shell.LibraryMatches(&fakeRelationshipQuerier{})
		if err != nil {
			t.Fatalf("LibraryMatches: %v", err)
		}
		svc, err := shell.NewFindRelatedService(clock.Now, library, nil)
		if !errors.Is(err, core.ErrRelatedCollaboratorRequired) || svc != nil || !strings.Contains(err.Error(), "source 1") {
			t.Errorf("svc = %v, err = %v; want nil and ErrCollaboratorRequired naming source 1", svc, err)
		}
	})
}

type lookupCounts struct {
	library, albums, artists atomic.Int32
}

func TestFindRelatedSources_ASubsetDispatchesExactlyTheLookupsPresent(t *testing.T) {
	cases := []struct {
		name                     string
		library, albums, artists bool
		wantKinds                []core.RelationshipKind
	}{
		{name: "none"},
		{name: "library only", library: true, wantKinds: []core.RelationshipKind{core.RelationshipLibraryMatches}},
		{name: "album only", albums: true, wantKinds: []core.RelationshipKind{core.RelationshipAlbumTracks}},
		{name: "artist only", artists: true, wantKinds: []core.RelationshipKind{core.RelationshipArtistAlbums}},
		{name: "library and album", library: true, albums: true, wantKinds: []core.RelationshipKind{core.RelationshipLibraryMatches, core.RelationshipAlbumTracks}},
		{name: "all three", library: true, albums: true, artists: true, wantKinds: []core.RelationshipKind{core.RelationshipLibraryMatches, core.RelationshipAlbumTracks, core.RelationshipArtistAlbums}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var counts lookupCounts
			querier := &scriptedQuerier{matches: func(string) ([]ports.RelatedTrackMatch, error) {
				counts.library.Add(1)
				return []ports.RelatedTrackMatch{{Title: "Lib", Artist: "Lib Artist"}}, nil
			}}
			albums := &scriptedAlbumProvider{tracks: func(string) ([]core.SearchResult, error) {
				counts.albums.Add(1)
				return manyResults("albumtrack", 2), nil
			}}
			artists := &scriptedArtistProvider{albums: func(string) ([]core.SearchResult, error) {
				counts.artists.Add(1)
				return manyResults("artistalbum", 2), nil
			}}
			var parts []searchtest.FindRelatedPart
			if tc.library {
				parts = append(parts, searchtest.RelatedLibrary(querier))
			}
			if tc.albums {
				parts = append(parts, searchtest.RelatedAlbumTracks(albums))
			}
			if tc.artists {
				parts = append(parts, searchtest.RelatedArtistAlbums(artists))
			}
			svc := searchtest.NewFindRelated(t, parts...)
			organic := []core.SearchResult{
				trackWithAlbum(0),
				memory.ArtistResult(core.ProviderDeezer, "dz-1", "Artist"),
			}

			got := svc.Execute(t.Context(), memory.NewUser(), organic)

			assertOneGroupPerKind(t, got, tc.wantKinds)
			assertOneLookupPerPresentSource(t, &counts, [3]bool{tc.library, tc.albums, tc.artists})
		})
	}
}

func assertOneGroupPerKind(t *testing.T, got []core.RelatedGroup, wantKinds []core.RelationshipKind) {
	t.Helper()
	want := map[core.RelationshipKind]int{}
	for _, kind := range wantKinds {
		want[kind] = 1
	}
	gotKinds := map[core.RelationshipKind]int{}
	for _, g := range got {
		gotKinds[g.Relationship]++
	}
	if len(gotKinds) != len(want) {
		t.Fatalf("groups by relationship = %v, want %v", gotKinds, want)
	}
	for kind, n := range want {
		if gotKinds[kind] != n {
			t.Errorf("groups by relationship = %v, want %v", gotKinds, want)
		}
	}
}

func assertOneLookupPerPresentSource(t *testing.T, counts *lookupCounts, present [3]bool) {
	t.Helper()
	wantCalls := [3]int32{}
	for i, isPresent := range present {
		if isPresent {
			wantCalls[i] = 1
		}
	}
	gotCalls := [3]int32{counts.library.Load(), counts.albums.Load(), counts.artists.Load()}
	if gotCalls != wantCalls {
		t.Errorf("lookups (library, albums, artists) = %v, want %v", gotCalls, wantCalls)
	}
}

func TestNewFindRelatedService_RefusesANilClock(t *testing.T) {
	svc, err := shell.NewFindRelatedService(nil)

	if svc != nil || !errors.Is(err, core.ErrRelatedCollaboratorRequired) {
		t.Fatalf("got (%v, %v), want a refusal wrapping ErrCollaboratorRequired", svc, err)
	}
}
