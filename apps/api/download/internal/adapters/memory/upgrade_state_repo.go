package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"slices"
	"sync"
)

const neverClaimed core.ClaimNumber = 0

type SettleCall struct {
	ClaimNumber core.ClaimNumber
	Keys        []core.SourceKey
	Reset       bool
}

type upgradeRow struct {
	progress core.UpgradeProgress
	rejected []core.SourceKey
}

type UpgradeState struct {
	mu            sync.Mutex
	now           clock.Func
	tracks        map[ids.TrackId]bool
	rows          map[ids.TrackId]*upgradeRow
	err           error
	attempts      []core.UpgradeAttempt
	gaveUp        []string
	settled       []SettleCall
	inPlaceWrites int
	picks         []core.UpgradeCandidate
	pickErr       error
	selection     core.UpgradeSelection
}

var (
	_ ports.UpgradeState = (*UpgradeState)(nil)
	_ ports.UpgradeStore = (*UpgradeState)(nil)
	_ ports.InPlaceState = (*UpgradeState)(nil)
)

func NewUpgradeState(now clock.Func, tracks ...ids.TrackId) *UpgradeState {
	return &UpgradeState{now: now, tracks: trackSet(tracks), rows: map[ids.TrackId]*upgradeRow{}}
}

func (s *UpgradeState) AddTrack(trackID ids.TrackId) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tracks[trackID] = true
}

func (s *UpgradeState) DeleteTrack(trackID ids.TrackId) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tracks, trackID)
	delete(s.rows, trackID)
}

func (s *UpgradeState) FailWith(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *UpgradeState) Seed(trackID ids.TrackId, snapshot core.UpgradeStateSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tracks[trackID] = true
	s.rows[trackID] = &upgradeRow{progress: snapshot.Progress, rejected: slices.Clone(snapshot.RejectedSourceKeys)}
}

func (s *UpgradeState) PickCandidates(picks []core.UpgradeCandidate, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.picks, s.pickErr = picks, err
}

func (s *UpgradeState) LastSelection() core.UpgradeSelection {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.selection
}

func (s *UpgradeState) Attempts() []core.UpgradeAttempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.attempts)
}

func (s *UpgradeState) GaveUp() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.gaveUp)
}

func (s *UpgradeState) Settled() []SettleCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.settled)
}

func (s *UpgradeState) InPlaceStateWrites() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inPlaceWrites
}

func (s *UpgradeState) row(trackID ids.TrackId) *upgradeRow {
	r, ok := s.rows[trackID]
	if !ok {
		r = &upgradeRow{}
		s.rows[trackID] = r
	}
	return r
}

func (s *UpgradeState) Candidates(_ context.Context, selection core.UpgradeSelection) ([]core.UpgradeCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.selection = selection
	return slices.Clone(s.picks), s.pickErr
}

func (s *UpgradeState) NoteAttempt(_ context.Context, trackID ids.TrackId, attempt core.UpgradeAttempt) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts = append(s.attempts, attempt)
	if s.err != nil {
		return 0, s.err
	}
	if !s.tracks[trackID] {
		return 0, fmt.Errorf("note upgrade attempt: %w", core.ErrTrackMissing)
	}
	r := s.row(trackID)
	if attempt.CountsAsTry {
		r.progress.Tries++
	}
	r.progress.TriedAt, r.progress.LastOutcome = s.now().UTC(), attempt.Outcome
	if attempt.RejectedSourceKey != "" {
		r.rejected = core.AppendRejectedSourceKeys(r.rejected, []core.SourceKey{attempt.RejectedSourceKey})
	}
	return r.progress.Tries, nil
}

func (s *UpgradeState) GiveUp(_ context.Context, trackID ids.TrackId, generation int, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gaveUp = append(s.gaveUp, reason)
	if s.err != nil {
		return s.err
	}
	if !s.tracks[trackID] {
		return nil
	}
	p := &s.row(trackID).progress
	p.BestAvailableGeneration, p.BestAvailableReason, p.BestAvailableAt, p.Tries = generation, reason, s.now().UTC(), 0
	return nil
}

func (s *UpgradeState) RecordInPlaceState(_ context.Context, trackID ids.TrackId, record core.InPlaceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inPlaceWrites++
	if s.err != nil {
		return s.err
	}
	if !s.tracks[trackID] {
		return nil
	}
	p := &s.row(trackID).progress
	p.InPlaceFailures, p.InPlaceGeneration, p.InPlaceAt = 0, record.Generation, s.now().UTC()
	if record.Basis != "" {
		p.InPlaceBasis = record.Basis
	}
	if record.BitErrorRate != 0 {
		p.InPlaceBitErrorRate = record.BitErrorRate
	}
	return nil
}

func (s *UpgradeState) NoteInPlaceError(_ context.Context, trackID ids.TrackId) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return 0, s.err
	}
	if !s.tracks[trackID] {
		return 0, fmt.Errorf("note in-place failure: %w", core.ErrTrackMissing)
	}
	p := &s.row(trackID).progress
	p.TriedAt, p.InPlaceFailures = s.now().UTC(), p.InPlaceFailures+1
	return p.InPlaceFailures, nil
}

func (s *UpgradeState) State(_ context.Context, trackID ids.TrackId) (core.UpgradeStateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return core.UpgradeStateSnapshot{}, s.err
	}
	r, ok := s.rows[trackID]
	if !ok {
		return core.UpgradeStateSnapshot{}, nil
	}
	return core.UpgradeStateSnapshot{Progress: r.progress, RejectedSourceKeys: slices.Clone(r.rejected)}, nil
}

func (s *UpgradeState) SettleAcquisition(_ context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, settlement core.UpgradeSettlement) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settled = append(s.settled, SettleCall{ClaimNumber: claimNumber, Keys: slices.Clone(settlement.RejectedSourceKeys), Reset: settlement.Evidence == core.ResetEvidence})
	if s.err != nil {
		return s.err
	}
	if err := claimNumber.CheckAgainst(neverClaimed); err != nil {
		return fmt.Errorf("settle track %s: %w", trackID, err)
	}
	if !s.tracks[trackID] {
		return fmt.Errorf("settle acquisition state: %w", core.ErrTrackMissing)
	}
	r := s.row(trackID)
	r.rejected = core.AppendRejectedSourceKeys(r.rejected, settlement.RejectedSourceKeys)
	if settlement.Evidence == core.ResetEvidence {
		r.progress = core.UpgradeProgress{}
	}
	return nil
}
