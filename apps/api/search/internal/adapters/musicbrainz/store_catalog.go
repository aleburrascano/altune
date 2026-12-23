package musicbrainz

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"context"
	"errors"
	"net/http"
)

var (
	ErrStoreClientRequired    = errors.New("musicbrainz store catalog: an HTTP client is required")
	ErrStoreUserAgentRequired = errors.New("musicbrainz store catalog: a user agent is required")
)

type StoreCatalog struct {
	client    *http.Client
	userAgent string
}

func NewStoreCatalog(client *http.Client, userAgent string) (*StoreCatalog, error) {
	return &StoreCatalog{client: client, userAgent: userAgent}, nil
}

func (c *StoreCatalog) ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error) {
	return store.NoChannel, nil
}

func (c *StoreCatalog) Candidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	return nil, nil
}

func (c *StoreCatalog) Artist(ctx context.Context, id core.MusicBrainzID) (store.Artist, error) {
	return store.Artist{}, nil
}

func (c *StoreCatalog) ReleaseGroup(ctx context.Context, id core.MusicBrainzID) (store.ReleaseGroup, error) {
	return store.ReleaseGroup{}, nil
}

func (c *StoreCatalog) Releases(ctx context.Context, releaseGroup core.MusicBrainzID) ([]store.Release, error) {
	return nil, nil
}

func (c *StoreCatalog) Recording(ctx context.Context, id core.MusicBrainzID) (store.Recording, error) {
	return store.Recording{}, nil
}
