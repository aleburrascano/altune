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
	evidence ports.AcquisitionEvidence
}

var _ ports.LibraryTracks = (*TrackLedger)(nil)

var errLedgerPortMissing = errors.New("download: the track ledger needs the library half, the upgrade state and the acquisition evidence, or rejected source keys and evidence are silently dropped")

func NewTrackLedger(library ports.TrackLibrary, state ports.UpgradeState, evidence ports.AcquisitionEvidence) (*TrackLedger, error) {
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
	acquired, err := l.evidence.Evidence(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("read acquisition evidence: %w", err)
	}
	snapshot.RejectedSourceKeys = state.RejectedSourceKeys
	snapshot.Evidence = core.StoredEvidence{Acquisition: acquired, Upgrade: state.Progress}
	return snapshot, nil
}

func (l *TrackLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	accepted := l.library.EvidenceAccepted(c)
	fate := core.KeepEvidence
	if accepted {
		fate = core.ResetEvidence
	}
	if err := l.settleUpgradeState(ctx, claim, c, fate); err != nil {
		return err
	}
	alongside := database.StepOf(database.NoTxWork)
	if accepted && c.Evidence != nil {
		alongside = l.evidence.Stage(claim.TrackID, *c.Evidence)
	}
	if err := l.library.Complete(ctx, claim, c, alongside); err != nil {
		return fmt.Errorf("complete track: %w", err)
	}
	return nil
}

func (l *TrackLedger) settleUpgradeState(ctx context.Context, claim core.TrackClaim, c core.Completion, evidence core.EvidenceFate) error {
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

func (l *TrackLedger) Refuse(ctx context.Context, claim core.TrackClaim) error {
	if err := l.library.Refuse(ctx, claim); err != nil {
		return fmt.Errorf("refuse track: %w", err)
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
