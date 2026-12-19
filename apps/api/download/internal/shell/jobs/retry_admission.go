package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const (
	RetryCooldown     = 60 * time.Second
	ReacquireCooldown = 60 * time.Second

	minRetryAfter = time.Second
)

const releaseTimeout = 5 * time.Second

type scheduleFunc = func() (core.ScheduleOutcome, error)

type cooldownGate struct {
	store    ports.CooldownStore
	kind     core.CooldownKind
	cooldown time.Duration
	timeout  clock.TimeoutFunc
}

func (g cooldownGate) run(ctx context.Context, trackID ids.TrackId, schedule scheduleFunc) (core.Admission, error) {
	at, ok, wait, err := g.store.Reserve(ctx, trackID, g.kind, g.cooldown)
	if errors.Is(err, core.ErrTrackMissing) {
		return core.Admission{Outcome: core.AdmissionTrackMissing}, nil
	}
	if err != nil {
		return core.Admission{}, fmt.Errorf("%s admission: %w", g.kind, err)
	}
	if !ok {
		return core.Admission{Outcome: core.AdmissionCoolingDown, RetryAfter: max(wait, minRetryAfter)}, nil
	}
	outcome, err := schedule()
	if err != nil || outcome != core.ScheduleAccepted {
		g.release(ctx, trackID, at)
	}
	if errors.Is(err, core.ErrTrackMissing) {
		return core.Admission{Outcome: core.AdmissionTrackMissing}, nil
	}
	if err != nil {
		return core.Admission{}, err
	}
	return admissionOf(outcome)
}

func admissionOf(outcome core.ScheduleOutcome) (core.Admission, error) {
	switch outcome {
	case core.ScheduleAccepted:
		return core.Admission{Outcome: core.AdmissionGranted}, nil
	case core.ScheduleJobInFlight:
		return core.Admission{Outcome: core.AdmissionJobInFlight}, nil
	case core.ScheduleShuttingDown:
		return core.Admission{Outcome: core.AdmissionShuttingDown}, nil
	case core.SchedulePaused:
		return core.Admission{Outcome: core.AdmissionPaused}, nil
	}
	return core.Admission{}, fmt.Errorf("admit a track: %s %d", outcome, int(outcome))
}

func (g cooldownGate) release(ctx context.Context, trackID ids.TrackId, at time.Time) {
	releaseCtx, cancel := background.DetachWith(ctx, g.timeout, releaseTimeout)
	defer cancel()
	if err := g.store.Release(releaseCtx, trackID, g.kind, at); err != nil {
		slog.WarnContext(ctx, "acquisition: cooldown release failed", "kind", string(g.kind), logging.KeyTrackID, trackID.String(), logging.KeyError, err)
	}
}

type RetryAdmission struct {
	gate cooldownGate
}

func NewRetryAdmission(store ports.CooldownStore, timeout clock.TimeoutFunc) *RetryAdmission {
	return &RetryAdmission{gate: cooldownGate{store: store, kind: core.CooldownRetry, cooldown: RetryCooldown, timeout: timeout}}
}

func (a *RetryAdmission) Admit(ctx context.Context, track *core.TrackSnapshot, schedule scheduleFunc) (core.Admission, error) {
	if track == nil || track.Status != core.TrackFailed {
		return core.Admission{Outcome: core.AdmissionTrackNotFailed}, nil
	}
	return a.gate.run(ctx, track.ID, schedule)
}

type ReacquireAdmission struct {
	gate cooldownGate
}

func NewReacquireAdmission(store ports.CooldownStore, timeout clock.TimeoutFunc) *ReacquireAdmission {
	return &ReacquireAdmission{gate: cooldownGate{store: store, kind: core.CooldownReacquire, cooldown: ReacquireCooldown, timeout: timeout}}
}

func (a *ReacquireAdmission) Admit(ctx context.Context, track *core.TrackSnapshot, schedule scheduleFunc) (core.Admission, error) {
	if track == nil || !track.Streamable {
		return core.Admission{Outcome: core.AdmissionTrackHasNoAudio}, nil
	}
	return a.gate.run(ctx, track.ID, schedule)
}
