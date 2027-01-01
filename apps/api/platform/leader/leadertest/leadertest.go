package leadertest

import (
	"altune/api/platform/leader"
	"altune/api/platform/leader/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"log/slog"
	"time"
)

var ErrLeadershipLost = core.ErrLeadershipLost

const Key leader.LockKey = 8_246_113_907_441_099

func Deps(locks leader.LockStore, changes ...func(*leader.Deps)) leader.Deps {
	d := leader.Deps{Locks: locks, Key: Key, Interval: time.Second, Now: clock.Now, NewTicker: clock.NewTicker, Timeout: clock.NewTimeout, Logger: slog.New(slog.DiscardHandler), Metrics: telemetry.NewRegistry()}
	for _, change := range changes {
		change(&d)
	}
	return d
}
