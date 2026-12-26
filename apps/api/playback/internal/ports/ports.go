package ports

import (
	"altune/api/playback/internal/core"
	"altune/api/shared/ids"
	"context"
)

type QueueStateRepository interface {
	Upsert(ctx context.Context, state *core.QueueState) error
	UpdatePosition(ctx context.Context, position *core.QueuePosition) error
	GetForUser(ctx context.Context, userId ids.UserId) (*core.QueueState, error)
	EraseForUser(ctx context.Context, userId ids.UserId) error
	EraseForUsers(ctx context.Context, userIds []ids.UserId) error
}

type QueueStateMetrics interface {
	CorruptStoredState()
	QueueStateOpTimedOut()
	QueueStateOpFailedTransient()
	QueueStateStaleWrite()
}

type RateLimitMetrics interface {
	QueueStateRateLimited()
}

type NowPlayingTrack struct {
	Id                ids.TrackId
	Title             string
	Artist            string
	ArtworkURL        *string
	DurationSeconds   *float64
	AcquisitionStatus string
}

type TrackSource interface {
	NowPlayingTrack(ctx context.Context, userId ids.UserId, id ids.TrackId) (*NowPlayingTrack, error)
}

type NowPlayingReader interface {
	Lookup(ctx context.Context, userId ids.UserId, trackId core.TrackID) (*NowPlayingTrack, error)
}

type EnrichmentMetrics interface {
	EnrichmentFailed()
	NowPlayingLookupTimedOut()
	EnrichmentBreakerRejected()
	EnrichmentBreakerOpened()
	EnrichmentBreakerClosed()
}

type OwnerScanPage struct {
	Orphaned []ids.UserId
	Next     ids.UserId
	Done     bool
}

type DeletedUserDataLister interface {
	ListOwnersWithoutIdentity(ctx context.Context, after ids.UserId, window int) (OwnerScanPage, error)
}

type DeletedUserDataCleaner interface {
	ReapErasedStates(ctx context.Context) (int64, error)
}

type LyricsSource interface {
	ResolveTrackID(ctx context.Context, artist, title string) (string, error)
	Lookup(ctx context.Context, trackID string) (core.Lyrics, error)
}

type LyricsMetrics interface {
	LyricsRateLimited()
}

type LyricsCacheMetrics interface {
	LyricsCacheHit()
	LyricsCacheMiss()
}

type LyricsCache interface {
	Get(ctx context.Context, key string) (core.Lyrics, bool, error)
	Set(ctx context.Context, key string, lyrics core.Lyrics) error
	GetNegative(ctx context.Context, key string) (bool, error)
	SetNegative(ctx context.Context, key string) error
}

type ErasureSweepMetrics interface {
	SweepIdle()
	QueueStateErased(n int)
	OwnerScanTimedOut()
	RetryOwnerDropped()
}
