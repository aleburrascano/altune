package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"context"
	"time"
)

type StoreFacts struct {
	Err   error
	Block bool
}

func NewStoreFacts() *StoreFacts {
	return &StoreFacts{}
}

func (f *StoreFacts) Recall(ctx context.Context, keys []store.Key) (map[store.Key]store.Recalled, error) {
	return map[store.Key]store.Recalled{}, nil
}

func (f *StoreFacts) Stored(ctx context.Context, key store.Key) (store.Stored, error) {
	return store.Stored{}, nil
}

func (f *StoreFacts) SaveLink(ctx context.Context, key store.Key, link store.Link, now time.Time) error {
	return nil
}

func (f *StoreFacts) SaveArtist(ctx context.Context, artist store.Artist, now time.Time) error {
	return nil
}

func (f *StoreFacts) SaveReleaseGroup(ctx context.Context, group store.ReleaseGroup, now time.Time) error {
	return nil
}

func (f *StoreFacts) SaveReleases(ctx context.Context, releaseGroup core.MusicBrainzID, releases store.Releases, now time.Time) error {
	return nil
}

func (f *StoreFacts) SaveRecording(ctx context.Context, recording store.Recording, now time.Time) error {
	return nil
}

func (f *StoreFacts) SaveListens(ctx context.Context, counts []store.ListenCount, now time.Time) error {
	return nil
}

func (f *StoreFacts) SaveCover(ctx context.Context, releaseGroup core.MusicBrainzID, cover store.Cover, now time.Time) error {
	return nil
}

func (f *StoreFacts) SaveCopyright(ctx context.Context, barcode store.Barcode, copyright store.Copyright, now time.Time) error {
	return nil
}
