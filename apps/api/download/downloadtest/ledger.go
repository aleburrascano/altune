package downloadtest

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"context"
	"strings"
	"testing"
)

type (
	Ledger      = memory.Ledger
	LedgerTrack = memory.LedgerTrack
)

var NewLedger = memory.NewLedger

type PipelineEvents = memory.PipelineEvents

var NewPipelineEvents = memory.NewPipelineEvents

func PendingTrack(track core.TrackSnapshot) LedgerTrack {
	track.ID, track.Status = ids.NewTrackId(), core.TrackPending
	track.Title = strings.TrimSpace(track.Title)
	if strings.TrimSpace(track.Album) == "" {
		track.Album = track.Title
	}
	return LedgerTrack{TrackSnapshot: track}
}

func MakeReady(track *LedgerTrack, audioRef core.AudioRef) {
	track.Status, track.AudioRef, track.FailureReason, track.Streamable = core.TrackReady, &audioRef, "", true
}

func CommittedTrack(t *testing.T, ledger *Ledger, id ids.TrackId) LedgerTrack {
	t.Helper()
	track, ok := ledger.Track(id)
	if !ok {
		t.Fatalf("track %s is missing from the ledger", id)
	}
	return track
}

type LiveContextLedger struct{ *Ledger }

func (l LiveContextLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return errtest.SurfaceValue(l.Ledger.Get(ctx, id, userId))
}

func (l LiveContextLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errtest.Surface(l.Ledger.Complete(ctx, claim, c))
}

func (l LiveContextLedger) RevertAt(ctx context.Context, track core.TrackSnapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errtest.Surface(l.Ledger.RevertAt(ctx, track))
}

func (l LiveContextLedger) Refuse(ctx context.Context, claim core.TrackClaim) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errtest.Surface(l.Ledger.Refuse(ctx, claim))
}

func (l LiveContextLedger) Fail(ctx context.Context, claim core.TrackClaim, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errtest.Surface(l.Ledger.Fail(ctx, claim, reason))
}
