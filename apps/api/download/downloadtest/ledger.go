package downloadtest

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/domain"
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

func PendingTrack(userId ids.UserId, title, artist, album string) LedgerTrack {
	title = strings.TrimSpace(title)
	if strings.TrimSpace(album) == "" {
		album = title
	}
	return LedgerTrack{TrackSnapshot: domain.TrackSnapshot{
		ID:     ids.NewTrackId(),
		UserId: userId,
		Title:  title,
		Artist: artist,
		Album:  album,
		Status: domain.TrackPending,
	}}
}

func MakeReady(track *LedgerTrack, audioRef string) {
	track.Status, track.AudioRef, track.FailureReason, track.Streamable = domain.TrackReady, &audioRef, "", true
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

func (l LiveContextLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*domain.TrackSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return errtest.SurfaceValue(l.Ledger.Get(ctx, id, userId))
}

func (l LiveContextLedger) Complete(ctx context.Context, id ids.TrackId, userId ids.UserId, fence domain.ClaimNumber, c domain.Completion) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errtest.Surface(l.Ledger.Complete(ctx, id, userId, fence, c))
}

func (l LiveContextLedger) RevertAt(ctx context.Context, track domain.TrackSnapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errtest.Surface(l.Ledger.RevertAt(ctx, track))
}

func (l LiveContextLedger) Fail(ctx context.Context, id ids.TrackId, userId ids.UserId, fence domain.ClaimNumber, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errtest.Surface(l.Ledger.Fail(ctx, id, userId, fence, reason))
}
