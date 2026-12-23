package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"context"
)

type Catalog struct {
	Channels map[core.ProviderExternalID]core.MusicBrainzID
	Found    map[store.Key][]store.Candidate
	Artists  map[core.MusicBrainzID]store.Artist
	Groups   map[core.MusicBrainzID]store.ReleaseGroup
	Editions map[core.MusicBrainzID][]store.Release
	Tracks   map[core.MusicBrainzID]store.Recording
	Err      error
}

func (c *Catalog) Calls() int { return 0 }

func (c *Catalog) CallsInLane() int { return 0 }

func (c *Catalog) ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error) {
	return store.NoChannel, nil
}

func (c *Catalog) Candidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	return nil, nil
}

func (c *Catalog) Artist(ctx context.Context, id core.MusicBrainzID) (store.Artist, error) {
	return store.Artist{}, nil
}

func (c *Catalog) ReleaseGroup(ctx context.Context, id core.MusicBrainzID) (store.ReleaseGroup, error) {
	return store.ReleaseGroup{}, nil
}

func (c *Catalog) Releases(ctx context.Context, releaseGroup core.MusicBrainzID) ([]store.Release, error) {
	return nil, nil
}

func (c *Catalog) Recording(ctx context.Context, id core.MusicBrainzID) (store.Recording, error) {
	return store.Recording{}, nil
}

type Listens struct {
	ByID map[core.MusicBrainzID]store.ListenCount
	Err  error
}

func (l *Listens) Calls() int { return 0 }

func (l *Listens) Counts(ctx context.Context, kind find.Kind, ids []core.MusicBrainzID) ([]store.ListenCount, error) {
	return nil, nil
}

type Covers struct {
	Fronts map[core.MusicBrainzID]string
	Err    error
}

func (c *Covers) Front(ctx context.Context, releaseGroup core.MusicBrainzID) (store.Cover, error) {
	return store.Cover{}, nil
}

type Credits struct {
	Copyrights map[store.Barcode]string
	Err        error
}

func (c *Credits) Copyright(ctx context.Context, barcode store.Barcode) (store.Copyright, error) {
	return store.Copyright{}, nil
}

type Lane struct{}

func (Lane) Enter(ctx context.Context) context.Context {
	return ctx
}
