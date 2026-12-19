package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	RetryCooldown     = 60 * time.Second
	ReacquireCooldown = 60 * time.Second

	minRetryAfter = time.Second
)

type cooldownRefusedError struct {
	wait time.Duration
}

func (e cooldownRefusedError) Error() string             { return core.ErrCooldownActive.Error() }
func (e cooldownRefusedError) Unwrap() error             { return core.ErrCooldownActive }
func (e cooldownRefusedError) RetryAfter() time.Duration { return max(e.wait, minRetryAfter) }

const releaseTimeout = 5 * time.Second

type cooldownGate struct {
	store    ports.CooldownStore
	kind     core.CooldownKind
	cooldown time.Duration
	timeout  clock.TimeoutFunc
}

func (g cooldownGate) run(ctx context.Context, trackID ids.TrackId, schedule func() error) error {
	at, ok, wait, err := g.store.Reserve(ctx, trackID, g.kind, g.cooldown)
	if err != nil {
		return fmt.Errorf("%s admission: %w", g.kind, err)
	}
	if !ok {
		return cooldownRefusedError{wait: wait}
	}
	if err := schedule(); err != nil {
		g.release(ctx, trackID, at)
		return err
	}
	return nil
}

func (g cooldownGate) release(ctx context.Context, trackID ids.TrackId, at time.Time) {
	relCtx, cancel := background.DetachWith(ctx, g.timeout, releaseTimeout)
	defer cancel()
	if err := g.store.Release(relCtx, trackID, g.kind, at); err != nil {
		slog.WarnContext(ctx, "acquisition: cooldown release failed", "kind", string(g.kind), logging.KeyTrackID, trackID.String(), logging.KeyError, err)
	}
}

type RetryAdmission struct {
	gate cooldownGate
}

func NewRetryAdmission(store ports.CooldownStore, timeout clock.TimeoutFunc) *RetryAdmission {
	return &RetryAdmission{gate: cooldownGate{store: store, kind: core.CooldownRetry, cooldown: RetryCooldown, timeout: timeout}}
}

func (a *RetryAdmission) Admit(ctx context.Context, track *core.TrackSnapshot, schedule func() error) error {
	if track == nil || track.Status != core.TrackFailed {
		return core.ErrRetryNotFailed
	}
	return a.gate.run(ctx, track.ID, schedule)
}

type ReacquireAdmission struct {
	gate cooldownGate
}

func NewReacquireAdmission(store ports.CooldownStore, timeout clock.TimeoutFunc) *ReacquireAdmission {
	return &ReacquireAdmission{gate: cooldownGate{store: store, kind: core.CooldownReacquire, cooldown: ReacquireCooldown, timeout: timeout}}
}

func (a *ReacquireAdmission) Admit(ctx context.Context, track *core.TrackSnapshot, schedule func() error) error {
	if track == nil || !track.Streamable {
		return core.ErrReacquireNotReady
	}
	return a.gate.run(ctx, track.ID, schedule)
}
