package playbacktest

import (
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/adapters/telemetry"
	"altune/api/playback/internal/domain"
)

type MetricsSnapshot = telemetry.Snapshot

var (
	ErrIdentityStoreUnavailable = domain.ErrIdentityStoreUnavailable
	DefaultQueueSaveLimit       = handler.DefaultQueueSaveLimit
)
