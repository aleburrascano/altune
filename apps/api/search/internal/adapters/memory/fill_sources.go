package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
)

type laneKey struct{}

type Lane struct{}

func (Lane) Enter(ctx context.Context) context.Context {
	return context.WithValue(ctx, laneKey{}, true)
}

func inLane(ctx context.Context) bool {
	marked, _ := ctx.Value(laneKey{}).(bool)
	return marked
}

type Catalog struct {
	mu          sync.Mutex
	calls       int
	callsInLane int
	Channels    map[core.ProviderExternalID]core.MusicBrainzID
	Found       map[store.Key][]store.Candidate
	Named       map[string][]store.Candidate
	Artists     map[core.MusicBrainzID]store.Artist
	Groups      map[core.MusicBrainzID]store.ReleaseGroup
	Editions    map[core.MusicBrainzID][]store.Release
	Tracks      map[core.MusicBrainzID]store.Recording
	Err         error
}

func (c *Catalog) Calls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

func (c *Catalog) CallsInLane() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.callsInLane
}

func refusal(ctx context.Context, set error) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("memory fill source: %w", err)
	}
	return set
}

func (c *Catalog) call(ctx context.Context) error {
	if err := refusal(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	if inLane(ctx) {
		c.callsInLane++
	}
	return c.Err
}

func (c *Catalog) ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error) {
	if err := c.call(ctx); err != nil {
		return store.NoChannel, err
	}
	if id, ok := c.Channels[channel]; ok {
		return store.ChannelOf(id), nil
	}
	return store.NoChannel, nil
}

func (c *Catalog) Candidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	if err := c.call(ctx); err != nil {
		return nil, err
	}
	return slices.Clone(c.Found[wanted.Key]), nil
}

func (c *Catalog) ArtistsNamed(ctx context.Context, name string) ([]store.Candidate, error) {
	if err := c.call(ctx); err != nil {
		return nil, err
	}
	return slices.Clone(c.Named[name]), nil
}

func (c *Catalog) AlbumCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	return c.Candidates(ctx, wanted)
}

func (c *Catalog) RecordingCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	return c.Candidates(ctx, wanted)
}

func (c *Catalog) Artist(ctx context.Context, id core.MusicBrainzID) (store.Artist, error) {
	if err := c.call(ctx); err != nil {
		return store.Artist{}, err
	}
	artist := c.Artists[id]
	artist.MusicBrainz = id
	return artist, nil
}

func (c *Catalog) ReleaseGroup(ctx context.Context, id core.MusicBrainzID) (store.ReleaseGroup, error) {
	if err := c.call(ctx); err != nil {
		return store.ReleaseGroup{}, err
	}
	group := c.Groups[id]
	group.MusicBrainz = id
	return group, nil
}

func (c *Catalog) Releases(ctx context.Context, releaseGroup core.MusicBrainzID) ([]store.Release, error) {
	if err := c.call(ctx); err != nil {
		return nil, err
	}
	return slices.Clone(c.Editions[releaseGroup]), nil
}

func (c *Catalog) Recording(ctx context.Context, id core.MusicBrainzID) (store.Recording, error) {
	if err := c.call(ctx); err != nil {
		return store.Recording{}, err
	}
	recording := c.Tracks[id]
	recording.MusicBrainz = id
	return recording, nil
}

type Listens struct {
	mu    sync.Mutex
	calls int
	ByID  map[core.MusicBrainzID]store.ListenCount
	Err   error
}

func (l *Listens) Calls() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls
}

func (l *Listens) Counts(ctx context.Context, _ find.Kind, ids []core.MusicBrainzID) ([]store.ListenCount, error) {
	if err := refusal(ctx, nil); err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
	if l.Err != nil {
		return nil, l.Err
	}
	counts := make([]store.ListenCount, len(ids))
	for i, id := range ids {
		counts[i] = cmp.Or(l.ByID[id], store.ListenCount{MusicBrainz: id})
	}
	return counts, nil
}

type Covers struct {
	Fronts map[core.MusicBrainzID]string
	Err    error
}

func (c *Covers) Front(ctx context.Context, releaseGroup core.MusicBrainzID) (store.Cover, error) {
	if err := refusal(ctx, c.Err); err != nil {
		return store.Cover{}, err
	}
	if url, ok := c.Fronts[releaseGroup]; ok {
		return store.Cover{URL: url, Found: true}, nil
	}
	return store.Cover{}, nil
}

type Credits struct {
	mu         sync.Mutex
	songCalls  int
	Copyrights map[store.Barcode]string
	Songs      map[store.AppleArtistID][]store.AppleSong
	Err        error
}

func (c *Credits) SongCalls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.songCalls
}

func (c *Credits) ArtistSongs(ctx context.Context, apple store.AppleArtistID) ([]store.AppleSong, error) {
	c.mu.Lock()
	c.songCalls++
	c.mu.Unlock()
	if err := refusal(ctx, c.Err); err != nil {
		return nil, err
	}
	return slices.Clone(c.Songs[apple]), nil
}

type Albums struct {
	mu      sync.Mutex
	queries []string
	Found   map[string][]artist.AlbumHit
	Failing map[string]error
	Err     error
}

func (a *Albums) Queries() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.queries)
}

func (a *Albums) FindAlbums(ctx context.Context, query string) ([]artist.AlbumHit, error) {
	a.mu.Lock()
	a.queries = append(a.queries, query)
	a.mu.Unlock()
	if err := refusal(ctx, cmp.Or(a.Failing[query], a.Err)); err != nil {
		return nil, err
	}
	return slices.Clone(a.Found[query]), nil
}

func (c *Credits) Copyright(ctx context.Context, barcode store.Barcode) (store.Copyright, error) {
	if err := refusal(ctx, c.Err); err != nil {
		return store.Copyright{}, err
	}
	if text, ok := c.Copyrights[barcode]; ok {
		return store.Copyright{Text: text, Found: true}, nil
	}
	return store.Copyright{}, nil
}
