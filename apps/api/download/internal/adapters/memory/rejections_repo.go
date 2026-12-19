package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

type rejectionKey struct {
	track  string
	source string
}

type rejectionRow struct {
	basis      *core.RejectionBasis
	rejectedAt time.Time
}

type RejectionRepo struct {
	mu        sync.Mutex
	now       clock.Func
	tracks    map[ids.TrackId]bool
	rows      map[rejectionKey]rejectionRow
	recorded  []core.CandidateRejectionRecord
	since     time.Time
	activeErr error
	recordErr error
}

var _ ports.RejectionStore = (*RejectionRepo)(nil)

func NewRejectionRepo(now clock.Func, tracks ...ids.TrackId) *RejectionRepo {
	return &RejectionRepo{now: now, tracks: trackSet(tracks), rows: map[rejectionKey]rejectionRow{}}
}

func (r *RejectionRepo) AddTrack(trackID ids.TrackId) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tracks[trackID] = true
}

func (r *RejectionRepo) FailActive(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.activeErr = err
}

func (r *RejectionRepo) FailRecord(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.recordErr = err
}

func (r *RejectionRepo) Seed(trackID ids.TrackId, prior ...core.PriorRejection) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tracks[trackID] = true
	at := r.now()
	for _, p := range prior {
		r.rows[rejectionKey{track: trackID.String(), source: p.SourceKey}] = rejectionRow{basis: p.Basis, rejectedAt: at}
	}
}

func (r *RejectionRepo) Recorded() []core.CandidateRejectionRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.recorded)
}

func (r *RejectionRepo) LastSince() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.since
}

func (r *RejectionRepo) Record(ctx context.Context, recs []core.CandidateRejectionRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.recordErr; err != nil {
		r.recorded = append(r.recorded, recs...)
		return err
	}
	if len(recs) == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	recs = slices.DeleteFunc(slices.Clone(recs), func(rec core.CandidateRejectionRecord) bool { return !r.tracks[rec.TrackID] })
	if slices.ContainsFunc(recs, func(rec core.CandidateRejectionRecord) bool { return rec.SourceKey == "" }) {
		return refusedRow("a rejection with no source key")
	}
	at := r.now()
	for _, rec := range recs {
		basis := rec.Basis
		r.rows[rejectionKey{track: rec.TrackID.String(), source: rec.SourceKey}] = rejectionRow{basis: &basis, rejectedAt: at}
	}
	r.recorded = append(r.recorded, recs...)
	return nil
}

func (r *RejectionRepo) Active(ctx context.Context, trackID ids.TrackId, since time.Time) ([]core.PriorRejection, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.since = since
	if err := r.activeErr; err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var active []core.PriorRejection
	for key, row := range r.rows {
		if key.track == trackID.String() && !row.rejectedAt.Before(since) {
			active = append(active, core.PriorRejection{SourceKey: key.source, Basis: row.basis})
		}
	}
	slices.SortFunc(active, func(a, b core.PriorRejection) int { return strings.Compare(a.SourceKey, b.SourceKey) })
	return active, nil
}
