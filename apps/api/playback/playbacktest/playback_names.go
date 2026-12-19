package playbacktest

import (
	"altune/api/playback/internal/adapters/telemetry"
	"altune/api/playback/internal/core"
)

type MetricsSnapshot = telemetry.Snapshot

var ErrIdentityStoreUnavailable = core.ErrIdentityStoreUnavailable
