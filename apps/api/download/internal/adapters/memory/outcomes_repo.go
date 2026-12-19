package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"maps"
	"sync"
	"time"
)

const outcomeSignalBuffer = 8

type OutcomeRepo struct {
	mu        sync.Mutex
	now       clock.Func
	tracks    map[ids.TrackId]bool
	recorded  []core.AcquisitionOutcome
	err       error
	hang      time.Duration
	after     func(time.Duration) <-chan time.Time
	calls     chan core.AcquisitionOutcome
	deadlines chan time.Duration
	ctxErrs   chan error
}

var _ ports.OutcomeRecorder = (*OutcomeRepo)(nil)

func NewOutcomeRepo(now clock.Func, tracks ...ids.TrackId) *OutcomeRepo {
	return &OutcomeRepo{
		now:       now,
		tracks:    trackSet(tracks),
		calls:     make(chan core.AcquisitionOutcome, outcomeSignalBuffer),
		deadlines: make(chan time.Duration, outcomeSignalBuffer),
		ctxErrs:   make(chan error, outcomeSignalBuffer),
	}
}

func (r *OutcomeRepo) AddTrack(trackID ids.TrackId) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tracks[trackID] = true
}

func (r *OutcomeRepo) knows(trackID ids.TrackId) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tracks[trackID]
}

func (r *OutcomeRepo) FailWith(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
}

func (r *OutcomeRepo) HangFor(d time.Duration, after func(time.Duration) <-chan time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hang, r.after = d, after
}

func (r *OutcomeRepo) Calls() chan core.AcquisitionOutcome { return r.calls }

func (r *OutcomeRepo) Deadlines() <-chan time.Duration { return r.deadlines }

func (r *OutcomeRepo) ContextErrors() <-chan error { return r.ctxErrs }

func (r *OutcomeRepo) Recorded(trackID ids.TrackId) []core.AcquisitionOutcome {
	r.mu.Lock()
	defer r.mu.Unlock()
	var got []core.AcquisitionOutcome
	for _, o := range r.recorded {
		if o.TrackID == trackID {
			got = append(got, o)
		}
	}
	return got
}

func (r *OutcomeRepo) Record(ctx context.Context, o core.AcquisitionOutcome) error {
	r.mu.Lock()
	recordErr, hang, after := r.err, r.hang, r.after
	r.mu.Unlock()
	r.signal(ctx)
	if hang > 0 {
		select {
		case <-after(hang):
		case <-ctx.Done():
			r.calls <- o
			return ctx.Err()
		}
	}
	r.calls <- o
	if recordErr != nil {
		return recordErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !r.knows(o.TrackID) {
		return nil
	}
	if err := checkOutcome(o); err != nil {
		return err
	}
	r.keep(o)
	return nil
}

func checkOutcome(o core.AcquisitionOutcome) error {
	switch o.Outcome {
	case core.JobSucceeded, core.JobFailed, core.JobCancelled, core.JobKept:
	case core.JobQueued, core.JobRunning, core.JobRetrying:
		return refusedRow(string(o.Outcome) + " is not an outcome")
	default:
		return refusedRow("unknown outcome " + string(o.Outcome))
	}
	if o.ElapsedMs < 0 || o.Source.Kbps < 0 || o.Stored.Bytes < 0 || o.Run < 0 || o.TargetSeconds < 0 || o.MeasuredSeconds < 0 {
		return refusedRow("a negative amount in an outcome")
	}
	return nil
}

func (r *OutcomeRepo) signal(ctx context.Context) {
	if deadline, ok := ctx.Deadline(); ok {
		select {
		case r.deadlines <- deadline.Sub(r.now()):
		default:
		}
	}
	select {
	case r.ctxErrs <- ctx.Err():
	default:
	}
}

func (r *OutcomeRepo) keep(o core.AcquisitionOutcome) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o.StageMs = maps.Clone(o.StageMs)
	if len(o.StageMs) == 0 {
		o.StageMs = nil
	}
	r.recorded = append(r.recorded, o)
}
