package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
)

type TrackLedger struct {
	library  ports.TrackLibrary
	state    ports.UpgradeState
	evidence ports.EvidenceCodec
}

var _ ports.LibraryTracks = (*TrackLedger)(nil)

var errLedgerPortMissing = errors.New("download: the track ledger needs the library half, the upgrade state and the evidence codec, or rejected source keys are silently dropped")

func NewTrackLedger(library ports.TrackLibrary, state ports.UpgradeState, evidence ports.EvidenceCodec) (*TrackLedger, error) {
	if library == nil || state == nil || evidence == nil {
		return nil, errLedgerPortMissing
	}
	return &TrackLedger{library: library, state: state, evidence: evidence}, nil
}

func (l *TrackLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	snapshot, err := l.library.Get(ctx, id, userId)
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	state, err := l.state.State(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("read upgrade state: %w", err)
	}
	snapshot.RejectedSourceKeys = state.RejectedSourceKeys
	if snapshot.Evidence, err = l.evidence.MergeUpgradeState(snapshot.Evidence, state.Evidence); err != nil {
		return nil, fmt.Errorf("merge upgrade evidence: %w", err)
	}
	return snapshot, nil
}

func (l *TrackLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	if err := l.settleUpgradeState(ctx, claim, c); err != nil {
		return err
	}
	if err := l.library.Complete(ctx, claim, c); err != nil {
		return fmt.Errorf("complete track: %w", err)
	}
	return nil
}

func (l *TrackLedger) settleUpgradeState(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	evidence := core.KeepEvidence
	if l.library.EvidenceAccepted(c) {
		evidence = core.ResetEvidence
	}
	if len(c.RejectedSourceKeys) == 0 && evidence == core.KeepEvidence {
		return nil
	}
	if _, err := l.library.Get(ctx, claim.TrackID, claim.UserID); err != nil {
		return fmt.Errorf("get track: %w", err)
	}
	err := l.state.SettleAcquisition(ctx, claim.TrackID, claim.Number, core.UpgradeSettlement{RejectedSourceKeys: c.RejectedSourceKeys, Evidence: evidence})
	if errors.Is(err, core.ErrTrackMissing) {
		return fmt.Errorf("settle upgrade state: %w: %w", core.ErrTrackNotFound, err)
	}
	if err != nil {
		return fmt.Errorf("settle upgrade state: %w", err)
	}
	return nil
}

func (l *TrackLedger) Fail(ctx context.Context, claim core.TrackClaim, reason string) error {
	if err := l.library.Fail(ctx, claim, reason); err != nil {
		return fmt.Errorf("fail track: %w", err)
	}
	return nil
}

func (l *TrackLedger) RevertAt(ctx context.Context, snapshot core.TrackSnapshot) error {
	if err := l.library.RevertAt(ctx, snapshot); err != nil {
		return fmt.Errorf("revert track: %w", err)
	}
	return nil
}

func (l *TrackLedger) AudioRefInUse(ctx context.Context, audioRef core.AudioRef, excludeTrackID ids.TrackId) (bool, error) {
	inUse, err := l.library.AudioRefInUse(ctx, audioRef, excludeTrackID)
	if err != nil {
		return false, fmt.Errorf("audio ref in use: %w", err)
	}
	return inUse, nil
}

func (l *TrackLedger) Next(from core.TrackStatus, event core.TrackEvent) (core.TrackStatus, error) {
	next, err := l.library.Next(from, event)
	if err != nil {
		return next, fmt.Errorf("next status: %w", err)
	}
	return next, nil
}

func (l *TrackLedger) Claimable() []core.TrackStatus { return l.library.Claimable() }

func (l *TrackLedger) Retryable() []core.TrackStatus { return l.library.Retryable() }

func (l *TrackLedger) Upgradable() []core.TrackStatus { return l.library.Upgradable() }

func (l *TrackLedger) RequeueStep(trackIDs []ids.TrackId) database.Step {
	return l.library.RequeueStep(trackIDs)
}

func (l *TrackLedger) Requeue(ctx context.Context, id ids.TrackId) error {
	if err := l.library.Requeue(ctx, id); err != nil {
		return fmt.Errorf("requeue: %w", err)
	}
	return nil
}
