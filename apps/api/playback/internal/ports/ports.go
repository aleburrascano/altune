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

type ErasureSweepMetrics interface {
	SweepIdle()
	QueueStateErased(n int)
	OwnerScanTimedOut()
	RetryOwnerDropped()
}
