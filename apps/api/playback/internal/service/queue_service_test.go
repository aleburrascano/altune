package service_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/playback/playbacktest"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

const (
	maxQueueLength      = 10000
	maxQueueStringBytes = 4096
)

type erroringNowPlaying struct {
	err error
}

func (f *erroringNowPlaying) Lookup(_ context.Context, _ ids.UserId, _ domain.TrackID) (*ports.NowPlayingTrack, error) {
	return nil, f.err
}

func TestQueueService_ResumeView_EmbedsCurrentTrack(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	reader := &playbacktest.NowPlaying{Tracks: map[domain.TrackID]*ports.NowPlayingTrack{
		playbacktest.Track("y"): {Id: trkId("y"), Title: "Track Y", Artist: "Artist", AcquisitionStatus: "ready"},
	}}
	svc := playbacktest.NewQueueService(t, repo, reader, clock.Now)
	user := playbacktest.NewUser()

	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("x"), playbacktest.Track("y")},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOff,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	view, err := svc.ResumeView(t.Context(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if view.CurrentTrack == nil {
		t.Fatal("expected current track to be embedded")
	}
	if view.CurrentTrack.Id != trkId("y") || view.CurrentTrack.Title != "Track Y" {
		t.Errorf("wrong current track embedded: %+v", view.CurrentTrack)
	}
	if view.CurrentTrackUnavailable {
		t.Error("a successful lookup must not mark the current track unavailable")
	}
}

func TestQueueService_ResumeView_UnknownTrackOmitsCurrentTrackWithoutFailing(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	readerKnowingNoTracks := &playbacktest.NowPlaying{Tracks: map[domain.TrackID]*ports.NowPlayingTrack{}}
	svc := playbacktest.NewQueueService(t, repo, readerKnowingNoTracks, clock.Now)
	user := playbacktest.NewUser()

	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("x"), playbacktest.Track("y")},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOff,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	view, err := svc.ResumeView(t.Context(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if view.CurrentTrack != nil {
		t.Errorf("expected no current track for unknown id, got %+v", view.CurrentTrack)
	}
	if view.CurrentTrackUnavailable {
		t.Error("an absent track is not a lookup failure; CurrentTrackUnavailable must stay false")
	}
	if view.State.CurrentIdx != 1 {
		t.Errorf("state should still resume: idx=%d", view.State.CurrentIdx)
	}
}

func TestQueueService_ResumeView_CatalogErrorDegradesButKeepsResume(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	catalogTimingOut := &erroringNowPlaying{err: errors.New("catalog db timeout")}
	svc := playbacktest.NewQueueService(t, repo, catalogTimingOut, clock.Now)
	user := playbacktest.NewUser()

	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("x"), playbacktest.Track("y")},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOff,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	view, err := svc.ResumeView(t.Context(), user)
	if err != nil {
		t.Fatalf("catalog enrichment error must not fail the resume: %v", err)
	}
	if view.CurrentTrack != nil {
		t.Errorf("expected no current track when lookup errors, got %+v", view.CurrentTrack)
	}
	if !view.CurrentTrackUnavailable {
		t.Error("a failed lookup must flag CurrentTrackUnavailable so it is not mistaken for nothing playing")
	}
	if view.State.CurrentIdx != 1 || len(view.State.TrackIds) != 2 {
		t.Errorf("queue snapshot must be preserved when enrichment fails: %+v", view.State)
	}
}

func TestQueueService_ResumeView_EnrichmentFailureLogsUserId(t *testing.T) {
	logs := playbacktest.CaptureLogs(t)
	repo := memory.NewQueueStateRepo(clock.Now)
	svc := playbacktest.NewQueueService(t, repo, &erroringNowPlaying{err: errors.New("catalog db timeout")}, clock.Now)
	user := playbacktest.NewUser()
	const nowPlayingId = "5f0c1a52-8d3e-4b6a-9f21-0c7e4d2a9b18"

	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("x"), nowPlayingId},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOff,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	if _, err := svc.ResumeView(logging.ContextWithSubjectUser(t.Context(), user.String()), user); err != nil {
		t.Fatalf("enrichment failure must not fail the resume: %v", err)
	}

	out := logs.String()
	if !strings.Contains(out, "resume.current_track_enrichment_failed") {
		t.Fatalf("expected an enrichment-failure log line, got %q", out)
	}
	if !strings.Contains(out, `"user_id":"`+user.String()+`"`) {
		t.Fatalf("enrichment-failure log line omits user_id; logs=%q", out)
	}
	if strings.Contains(out, nowPlayingId) || strings.Contains(out, "track_id") {
		t.Fatalf("enrichment-failure log line leaks the raw track id; logs=%q", out)
	}
}

func TestQueueService_ResumeView_CanceledLookupDegradesButKeepsResume(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	clientDisconnected := &erroringNowPlaying{err: context.Canceled}
	svc := playbacktest.NewQueueService(t, repo, clientDisconnected, clock.Now)
	user := playbacktest.NewUser()

	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("x"), playbacktest.Track("y")},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOff,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	view, err := svc.ResumeView(t.Context(), user)
	if err != nil {
		t.Fatalf("canceled lookup must not become a 500: %v", err)
	}
	if view.CurrentTrack != nil {
		t.Errorf("expected no current track when lookup is canceled, got %+v", view.CurrentTrack)
	}
}

func TestQueueService_ResumeView_UnsavedEmptyQueueOmitsCurrentTrack(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	reader := &playbacktest.NowPlaying{Tracks: map[domain.TrackID]*ports.NowPlayingTrack{}}
	svc := playbacktest.NewQueueService(t, repo, reader, clock.Now)
	userWithNoSavedQueue := playbacktest.NewUser()

	view, err := svc.ResumeView(t.Context(), userWithNoSavedQueue)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if view.CurrentTrack != nil {
		t.Errorf("expected no current track for empty queue, got %+v", view.CurrentTrack)
	}
}

func TestQueueService_ResumeView_OutOfRangeIdxOmitsCurrentTrack(t *testing.T) {
	for _, tt := range []struct {
		name     string
		trackIds []domain.TrackID
		idx      int
	}{
		{name: "empty queue non-zero idx", trackIds: []domain.TrackID{}, idx: 3},
		{name: "idx past end", trackIds: []domain.TrackID{domain.TrackID(string(playbacktest.Track("x")))}, idx: 1},
		{name: "negative idx", trackIds: []domain.TrackID{domain.TrackID(string(playbacktest.Track("x")))}, idx: -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewQueueStateRepo(clock.Now)
			failIfLookedUp := &erroringNowPlaying{err: errors.New("lookup must not be called")}
			svc := playbacktest.NewQueueService(t, repo, failIfLookedUp, clock.Now)
			user := playbacktest.NewUser()
			repo.Seed(&domain.QueueState{UserId: user, TrackIds: tt.trackIds, CurrentIdx: tt.idx})

			view, err := svc.ResumeView(t.Context(), user)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if view.CurrentTrack != nil || view.CurrentTrackUnavailable {
				t.Errorf("expected no current track and no lookup, got %+v", view)
			}
		})
	}
}

func TestQueueService_Save_PersistsValidState(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	svc := playbacktest.NewQueueService(t, repo, &playbacktest.NowPlaying{}, clock.Now)
	user := playbacktest.NewUser()

	err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("a"), playbacktest.Track("b"), playbacktest.Track("c")},
		CurrentIdx: 2,
		PositionMs: 1000,
		RepeatMode: domain.RepeatAll,
		SourceId:   "library",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, _ := repo.GetForUser(t.Context(), user)
	if got == nil {
		t.Fatal("expected state to be persisted")
	}
	if got.CurrentIdx != 2 || got.RepeatMode != domain.RepeatAll {
		t.Errorf("persisted state mismatch: idx=%d repeat=%v", got.CurrentIdx, got.RepeatMode)
	}
}

func TestQueueService_StampsEveryStateWithTheInjectedClock(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	stamp := time.Date(2026, 11, 25, 9, 30, 0, 0, time.UTC)
	svc := playbacktest.NewQueueService(t, repo, &playbacktest.NowPlaying{}, func() time.Time { return stamp })
	user := playbacktest.NewUser()
	ctx := t.Context()

	empty, err := svc.Resume(ctx, user)
	if err != nil || !empty.UpdatedAt.Equal(stamp) {
		t.Fatalf("Resume of an unknown user = %v/%v, want an empty state stamped %v", empty, err, stamp)
	}
	stamp = stamp.Add(time.Minute)
	if err := svc.Save(ctx, user, service.SaveQueueStateInput{TrackIds: []domain.TrackID{playbacktest.Track("a"), playbacktest.Track("b")}, NaturalOrder: []domain.TrackID{playbacktest.Track("a"), playbacktest.Track("b")}, RepeatMode: domain.RepeatOff}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	saved, _ := repo.GetForUser(ctx, user)
	if saved == nil || !saved.UpdatedAt.Equal(stamp) {
		t.Fatalf("saved state = %+v, want UpdatedAt %v", saved, stamp)
	}
	stamp = stamp.Add(time.Minute)
	if err := svc.SavePosition(ctx, user, service.SaveQueuePositionInput{CurrentIdx: 1, CurrentTrackId: playbacktest.Track("b"), PositionMs: 5}); err != nil {
		t.Fatalf("SavePosition: %v", err)
	}
	moved, _ := repo.GetForUser(ctx, user)
	if moved == nil || !moved.UpdatedAt.Equal(stamp) {
		t.Fatalf("state after a position save = %+v, want UpdatedAt %v", moved, stamp)
	}
}

func TestNewQueueService_RefusesAMissingCollaborator(t *testing.T) {
	cases := map[string]struct {
		repo       ports.QueueStateRepository
		nowPlaying ports.NowPlayingReader
		now        clock.Func
	}{
		"no repository":         {nowPlaying: &playbacktest.NowPlaying{}, now: clock.Now},
		"no now-playing reader": {repo: memory.NewQueueStateRepo(clock.Now), now: clock.Now},
		"no clock":              {repo: memory.NewQueueStateRepo(clock.Now), nowPlaying: &playbacktest.NowPlaying{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			svc, err := service.NewQueueService(tc.repo, tc.nowPlaying, tc.now)

			if !errors.Is(err, domain.ErrCollaboratorRequired) || svc != nil {
				t.Fatalf("NewQueueService(%s) = (%v, %v), want ErrCollaboratorRequired and no service", name, svc, err)
			}
			if !strings.Contains(err.Error(), "NewQueueService") {
				t.Fatalf("error %q does not name the constructor", err)
			}
		})
	}
}

func TestQueueService_SavePosition_MovesPositionWithinStoredQueue(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	svc := playbacktest.NewQueueService(t, repo, &playbacktest.NowPlaying{}, clock.Now)
	user := playbacktest.NewUser()
	ctx := t.Context()
	if err := svc.Save(ctx, user, service.SaveQueueStateInput{
		TrackIds: []domain.TrackID{playbacktest.Track("a"), playbacktest.Track("b"), playbacktest.Track("c")}, NaturalOrder: []domain.TrackID{playbacktest.Track("c"), playbacktest.Track("b"), playbacktest.Track("a")}, CurrentIdx: 0, PositionMs: 1000, RepeatMode: domain.RepeatAll,
	}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if err := svc.SavePosition(ctx, user, service.SaveQueuePositionInput{CurrentIdx: 1, CurrentTrackId: playbacktest.Track("b"), PositionMs: 42000}); err != nil {
		t.Fatalf("SavePosition: %v", err)
	}

	got, _ := repo.GetForUser(ctx, user)
	if got == nil {
		t.Fatal("stored state vanished after a position save")
	}
	if got.CurrentIdx != 1 || got.PositionMs != 42000 {
		t.Errorf("position not saved: idx=%d position=%d", got.CurrentIdx, got.PositionMs)
	}
	if playbacktest.JoinTrackIds(got.TrackIds) != strings.Join([]string{string(playbacktest.Track("a")), string(playbacktest.Track("b")), string(playbacktest.Track("c"))}, ",") || playbacktest.JoinTrackIds(got.NaturalOrder) != strings.Join([]string{string(playbacktest.Track("c")), string(playbacktest.Track("b")), string(playbacktest.Track("a"))}, ",") || got.RepeatMode != domain.RepeatAll {
		t.Errorf("a position-only save changed the rest of the queue: %+v", got)
	}
}

func TestQueueService_SavePosition_RejectsInvalidInputWithoutWriting(t *testing.T) {
	tests := []struct {
		name  string
		input service.SaveQueuePositionInput
	}{
		{name: "missing track id", input: service.SaveQueuePositionInput{CurrentIdx: 0, PositionMs: 1}},
		{name: "negative position", input: service.SaveQueuePositionInput{CurrentTrackId: playbacktest.Track("a"), PositionMs: -1}},
		{name: "negative index", input: service.SaveQueuePositionInput{CurrentIdx: -1, CurrentTrackId: playbacktest.Track("a")}},
		{name: "index past max queue", input: service.SaveQueuePositionInput{CurrentIdx: maxQueueLength, CurrentTrackId: playbacktest.Track("a")}},
		{name: "NUL in track id", input: service.SaveQueuePositionInput{CurrentTrackId: "a\x00"}},
		{name: "oversized track id", input: service.SaveQueuePositionInput{CurrentTrackId: domain.TrackID(strings.Repeat("a", maxQueueStringBytes+1))}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := playbacktest.NewQueueService(t, &panickingRepo{}, &playbacktest.NowPlaying{}, clock.Now)
			err := svc.SavePosition(t.Context(), playbacktest.NewUser(), tt.input)
			var invalid *domain.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("SavePosition(%+v) = %v, want a validation error", tt.input, err)
			}
		})
	}
}

func TestQueueService_SavePosition_UnmatchedQueueIsConflict(t *testing.T) {
	svc := playbacktest.NewQueueService(t, memory.NewQueueStateRepo(clock.Now), &playbacktest.NowPlaying{}, clock.Now)

	err := svc.SavePosition(t.Context(), playbacktest.NewUser(), service.SaveQueuePositionInput{CurrentTrackId: playbacktest.Track("a"), PositionMs: 1})

	if !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("SavePosition with nothing stored = %v, want ErrQueuePositionMismatch", err)
	}
}

type panickingRepo struct{ *memory.QueueStateRepo }

func (*panickingRepo) UpdatePosition(context.Context, *domain.QueuePosition) error {
	panic("an invalid position reached the repository")
}

func TestQueueService_Resume_ReturnsEmptyWhenNoneStored(t *testing.T) {
	svc := playbacktest.NewQueueService(t, memory.NewQueueStateRepo(clock.Now), &playbacktest.NowPlaying{}, clock.Now)

	state, err := svc.Resume(t.Context(), playbacktest.NewUser())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state == nil {
		t.Fatal("Resume must never return nil")
	}
	if len(state.TrackIds) != 0 || state.RepeatMode != domain.RepeatOff {
		t.Errorf("expected empty snapshot, got %+v", state)
	}
}

func TestQueueService_Forget_ErasesPersistedState(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	svc := playbacktest.NewQueueService(t, repo, &playbacktest.NowPlaying{}, clock.Now)
	user := playbacktest.NewUser()

	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("a"), playbacktest.Track("b")},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOff,
		SourceId:   "search:mac demarco",
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if stored, _ := repo.GetForUser(t.Context(), user); stored == nil {
		t.Fatal("precondition: state must be persisted before erasure")
	}

	if err := svc.Forget(t.Context(), user); err != nil {
		t.Fatalf("Forget: %v", err)
	}

	stored, err := repo.GetForUser(t.Context(), user)
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after Forget: err = %v, want ErrQueueStateNotFound", err)
	}
	if stored != nil {
		t.Fatalf("queue state (incl. free-text search source_id) survived erasure: %+v", stored)
	}
}

func TestQueueService_Forget_IsIdempotentForUnknownUser(t *testing.T) {
	svc := playbacktest.NewQueueService(t, memory.NewQueueStateRepo(clock.Now), &playbacktest.NowPlaying{}, clock.Now)
	if err := svc.Forget(t.Context(), playbacktest.NewUser()); err != nil {
		t.Fatalf("erasing a user with no stored state must not error: %v", err)
	}
}

func TestQueueService_Forget_LeavesAnAuditRecord(t *testing.T) {
	logs := playbacktest.CaptureLogs(t)
	svc := playbacktest.NewQueueService(t, memory.NewQueueStateRepo(clock.Now), &playbacktest.NowPlaying{}, clock.Now)
	user := playbacktest.NewUser()
	const privateSourceId = "search:mac demarco"
	const privateTrackId = "3b9c77e4-5d1a-4f0e-9c2b-7a6e1f4d8c30"
	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("a"), privateTrackId},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOff,
		SourceId:   privateSourceId,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	erasureRequested := clock.Now().UTC()

	if err := svc.Forget(t.Context(), user); err != nil {
		t.Fatalf("Forget: %v", err)
	}

	rec := auditRecord(t, logs, "playback.queue_state_forgotten")
	if rec["action"] != "queue_state.forget" {
		t.Errorf("action = %v, want queue_state.forget", rec["action"])
	}
	if rec["user_id"] != user.String() {
		t.Errorf("actor user_id = %v, want %q", rec["user_id"], user.String())
	}
	if rec["object"] != "playback_queue_state" {
		t.Errorf("object = %v, want playback_queue_state", rec["object"])
	}
	if rec["trigger"] != "self" {
		t.Errorf("trigger = %v, want self", rec["trigger"])
	}
	at, err := time.Parse(time.RFC3339Nano, fmt.Sprint(rec["time"]))
	if err != nil {
		t.Fatalf("time = %v is not a timestamp: %v", rec["time"], err)
	}
	if at.Before(erasureRequested.Add(-time.Second)) || at.After(clock.Now().UTC().Add(time.Second)) {
		t.Errorf("time = %v, want the instant of the erasure (~%v)", at, erasureRequested)
	}
	if out := logs.String(); strings.Contains(out, privateSourceId) || strings.Contains(out, privateTrackId) {
		t.Errorf("the audit trail leaks the PII it says was erased; logs=%s", out)
	}
}

func TestQueueService_Forget_FailedErasureIsNotAudited(t *testing.T) {
	logs := playbacktest.CaptureLogs(t)
	dbDown := errors.New("connection refused")
	svc := playbacktest.NewQueueService(t, &undeletableQueueRepo{Err: dbDown}, &playbacktest.NowPlaying{}, clock.Now)

	if err := svc.Forget(t.Context(), playbacktest.NewUser()); !errors.Is(err, dbDown) {
		t.Fatalf("a failed delete must propagate, got %v", err)
	}

	if out := logs.String(); strings.Contains(out, "playback.queue_state_forgotten") {
		t.Errorf("an erasure that never happened was audited as done; logs=%s", out)
	}
}

func TestQueueService_Resume_ReturnsStored(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	svc := playbacktest.NewQueueService(t, repo, &playbacktest.NowPlaying{}, clock.Now)
	user := playbacktest.NewUser()

	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:   []domain.TrackID{playbacktest.Track("x"), playbacktest.Track("y")},
		CurrentIdx: 1,
		RepeatMode: domain.RepeatOne,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	state, err := svc.Resume(t.Context(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state.CurrentIdx != 1 || state.RepeatMode != domain.RepeatOne {
		t.Errorf("resumed state mismatch: %+v", state)
	}
}

type failingQueueRepo struct {
	*memory.QueueStateRepo
	err error
}

func (r *failingQueueRepo) GetForUser(_ context.Context, _ ids.UserId) (*domain.QueueState, error) {
	return nil, r.err
}

func corruptStoredRow() error {
	return fmt.Errorf("corrupt stored queue state: invalid repeat mode %q: %w", "sideways", domain.ErrCorruptStoredState)
}

func TestQueueService_Resume_CorruptStoredRowFallsBackToEmpty(t *testing.T) {
	stamp := time.Date(2026, 11, 25, 9, 30, 0, 0, time.UTC)
	svc := playbacktest.NewQueueService(t, &failingQueueRepo{err: corruptStoredRow()}, &playbacktest.NowPlaying{}, func() time.Time { return stamp })
	user := playbacktest.NewUser()

	state, err := svc.Resume(t.Context(), user)
	if err != nil {
		t.Fatalf("corrupt stored row must degrade to an empty queue, got error: %v", err)
	}
	if state == nil || len(state.TrackIds) != 0 || state.UserId != user {
		t.Fatalf("expected empty queue state for the user, got %+v", state)
	}
	if !state.UpdatedAt.Equal(stamp) {
		t.Errorf("empty state UpdatedAt = %v, want the injected clock's %v", state.UpdatedAt, stamp)
	}
}

func TestQueueService_ResumeView_CorruptStoredRowFallsBackToEmpty(t *testing.T) {
	svc := playbacktest.NewQueueService(t, &failingQueueRepo{err: corruptStoredRow()}, &playbacktest.NowPlaying{}, clock.Now)

	view, err := svc.ResumeView(t.Context(), playbacktest.NewUser())
	if err != nil {
		t.Fatalf("corrupt stored row must not 500 the resume endpoint: %v", err)
	}
	if len(view.State.TrackIds) != 0 || view.CurrentTrack != nil {
		t.Errorf("expected an empty resume view, got %+v", view)
	}
}

func TestQueueService_Resume_InfrastructureErrorStillFails(t *testing.T) {
	dbDown := errors.New("connection refused")
	svc := playbacktest.NewQueueService(t, &failingQueueRepo{err: dbDown}, &playbacktest.NowPlaying{}, clock.Now)

	if _, err := svc.Resume(t.Context(), playbacktest.NewUser()); !errors.Is(err, dbDown) {
		t.Fatalf("non-corruption repo errors must still propagate, got %v", err)
	}
}
