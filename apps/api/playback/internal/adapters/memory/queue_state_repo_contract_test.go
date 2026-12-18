package memory_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/adapters/persistence"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"errors"
	"slices"
	"testing"
	"time"
)

type noMetrics struct{}

func (noMetrics) CorruptStoredState()          {}
func (noMetrics) QueueStateOpTimedOut()        {}
func (noMetrics) QueueStateOpFailedTransient() {}
func (noMetrics) QueueStateStaleWrite()        {}

type subject struct {
	repo       ports.QueueStateRepository
	now        clock.Func
	ageErasure func(t *testing.T, user ids.UserId, by time.Duration)
	forget     func(t *testing.T, user ids.UserId)
}

const erasureSaveGrace = 3 * time.Second

func queueStateSubjects() map[string]func(t *testing.T) subject {
	return map[string]func(t *testing.T) subject{
		"memory": func(*testing.T) subject {
			at := clock.Now()
			now := func() time.Time { return at }
			return subject{
				repo:       memory.NewQueueStateRepo(now),
				now:        now,
				ageErasure: func(_ *testing.T, _ ids.UserId, by time.Duration) { at = at.Add(by) },
				forget:     func(*testing.T, ids.UserId) {},
			}
		},
		"postgres": func(t *testing.T) subject {
			dbtest.RequireIntegration(t)
			pool := dbtest.Pool(t)
			repo, err := persistence.NewPostgresQueueStateRepository(pool, noMetrics{}, clock.Now)
			if err != nil {
				t.Fatalf("NewPostgresQueueStateRepository: %v", err)
			}
			return subject{
				repo: repo,
				now:  clock.Now,
				ageErasure: func(t *testing.T, user ids.UserId, by time.Duration) {
					t.Helper()
					if _, err := pool.Exec(t.Context(),
						`UPDATE playback_queue_state SET erased_at = erased_at - $2::bigint * interval '1 microsecond', updated_at = updated_at - $2::bigint * interval '1 microsecond' WHERE user_id = $1`,
						user.UUID(), by.Microseconds()); err != nil {
						t.Fatalf("age the erasure: %v", err)
					}
				},
				forget: func(t *testing.T, user ids.UserId) {
					t.Helper()
					if _, err := pool.Exec(timingtest.CleanupContext(t), `DELETE FROM playback_queue_state WHERE user_id = $1`, user.UUID()); err != nil {
						t.Errorf("remove the test row: %v", err)
					}
				},
			}
		},
	}
}

func newUser(t *testing.T, s subject) ids.UserId {
	t.Helper()
	user := ids.NewUserId(ids.Real())
	t.Cleanup(func() { s.forget(t, user) })
	return user
}

func stateOf(t *testing.T, user ids.UserId, at time.Time, tracks ...domain.TrackID) *domain.QueueState {
	t.Helper()
	state, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:     user,
		TrackIds:   tracks,
		CurrentIdx: 1,
		PositionMs: 4200,
		RepeatMode: domain.RepeatAll,
	}, at)
	if err != nil {
		t.Fatalf("build a queue state: %v", err)
	}
	return state
}

func aTrack() domain.TrackID { return domain.TrackID(ids.Real().String()) }

func TestQueueStateRepo_KeepsTheRepositoryContract(t *testing.T) {
	contract := map[string]func(t *testing.T, s subject){
		"a user with nothing stored is not found":                        contractUnknownUserIsNotFound,
		"a saved state reads back whole":                                 contractSavedStateReadsBackWhole,
		"a newer save replaces the stored state":                         contractNewerSaveReplaces,
		"an older save is refused as stale and changes nothing":          contractOlderSaveIsStale,
		"a position moves within the stored queue and keeps its tracks":  contractPositionMoves,
		"a position for a track not at that index is a mismatch":         contractPositionTrackMismatch,
		"a position for a user with nothing stored is a mismatch":        contractPositionWithoutState,
		"a position one past the end of the stored queue is a mismatch":  contractPositionPastTheEnd,
		"a deleted state is not found and deleting twice is fine":        contractDeleteIsIdempotent,
		"a save handled before the forget does not bring the state back": contractSaveBeforeForgetStaysGone,
		"users do not see each other's state":                            contractUsersAreIsolated,
		"a save inside the grace after an erasure is refused":            contractSaveInsideTheEraseGraceIsRefused,
		"a save after the grace following an erasure applies":            contractSaveAfterTheEraseGraceApplies,
	}
	for impl, build := range queueStateSubjects() {
		for name, check := range contract {
			t.Run(impl+"/"+name, func(t *testing.T) { check(t, build(t)) })
		}
	}
}

func contractUnknownUserIsNotFound(t *testing.T, s subject) {
	_, err := s.repo.GetForUser(t.Context(), newUser(t, s))
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser = %v, want ErrQueueStateNotFound", err)
	}
}

func contractSavedStateReadsBackWhole(t *testing.T, s subject) {
	user := newUser(t, s)
	want := stateOf(t, user, s.now(), aTrack(), aTrack(), aTrack())

	if err := s.repo.Upsert(t.Context(), want); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	got, err := s.repo.GetForUser(t.Context(), user)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if !slices.Equal(got.TrackIds, want.TrackIds) || got.CurrentIdx != want.CurrentIdx || got.PositionMs != want.PositionMs ||
		got.Shuffled != want.Shuffled || got.RepeatMode != want.RepeatMode || got.SourceId != want.SourceId {
		t.Fatalf("read back %+v, want %+v", got, want)
	}
}

func contractNewerSaveReplaces(t *testing.T, s subject) {
	user := newUser(t, s)
	now := s.now()
	first := stateOf(t, user, now.Add(-time.Second), aTrack(), aTrack())
	second := stateOf(t, user, now, aTrack(), aTrack(), aTrack())

	for _, state := range []*domain.QueueState{first, second} {
		if err := s.repo.Upsert(t.Context(), state); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
	}
	got, _ := s.repo.GetForUser(t.Context(), user)

	if !slices.Equal(got.TrackIds, second.TrackIds) {
		t.Fatalf("stored tracks %v, want the newer save %v", got.TrackIds, second.TrackIds)
	}
}

func contractOlderSaveIsStale(t *testing.T, s subject) {
	user := newUser(t, s)
	now := s.now()
	stored := stateOf(t, user, now, aTrack(), aTrack())
	older := stateOf(t, user, now.Add(-time.Minute), aTrack(), aTrack(), aTrack())
	if err := s.repo.Upsert(t.Context(), stored); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	err := s.repo.Upsert(t.Context(), older)
	got, _ := s.repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(older) = %v, want ErrStaleQueueWrite", err)
	}
	if !slices.Equal(got.TrackIds, stored.TrackIds) {
		t.Fatalf("a refused save changed the stored tracks to %v", got.TrackIds)
	}
}

func contractPositionMoves(t *testing.T, s subject) {
	user := newUser(t, s)
	tracks := []domain.TrackID{aTrack(), aTrack(), aTrack()}
	if err := s.repo.Upsert(t.Context(), stateOf(t, user, s.now().Add(-time.Second), tracks...)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: 2, CurrentTrackId: tracks[2], PositionMs: 9000}, s.now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	if err := s.repo.UpdatePosition(t.Context(), position); err != nil {
		t.Fatalf("UpdatePosition: %v", err)
	}
	got, _ := s.repo.GetForUser(t.Context(), user)

	if got.CurrentIdx != 2 || got.PositionMs != 9000 || !slices.Equal(got.TrackIds, tracks) {
		t.Fatalf("after UpdatePosition got %+v, want idx 2, 9000ms and the same tracks", got)
	}
}

func contractPositionTrackMismatch(t *testing.T, s subject) {
	user := newUser(t, s)
	tracks := []domain.TrackID{aTrack(), aTrack()}
	if err := s.repo.Upsert(t.Context(), stateOf(t, user, s.now().Add(-time.Second), tracks...)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: 0, CurrentTrackId: tracks[1], PositionMs: 1}, s.now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	if err := s.repo.UpdatePosition(t.Context(), position); !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition = %v, want ErrQueuePositionMismatch", err)
	}
}

func contractPositionPastTheEnd(t *testing.T, s subject) {
	user := newUser(t, s)
	tracks := []domain.TrackID{aTrack(), aTrack()}
	if err := s.repo.Upsert(t.Context(), stateOf(t, user, s.now().Add(-time.Second), tracks...)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: len(tracks), CurrentTrackId: tracks[1], PositionMs: 1}, s.now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	err = s.repo.UpdatePosition(t.Context(), position)

	if !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition = %v, want ErrQueuePositionMismatch", err)
	}
}

func contractPositionWithoutState(t *testing.T, s subject) {
	user := newUser(t, s)
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: 0, CurrentTrackId: aTrack(), PositionMs: 1}, s.now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	if err := s.repo.UpdatePosition(t.Context(), position); !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition = %v, want ErrQueuePositionMismatch", err)
	}
}

func contractDeleteIsIdempotent(t *testing.T, s subject) {
	user := newUser(t, s)
	if err := s.repo.Upsert(t.Context(), stateOf(t, user, s.now(), aTrack(), aTrack())); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	for range 2 {
		if err := s.repo.DeleteForUser(t.Context(), user); err != nil {
			t.Fatalf("DeleteForUser: %v", err)
		}
	}
	_, err := s.repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after delete = %v, want ErrQueueStateNotFound", err)
	}
}

func contractSaveBeforeForgetStaysGone(t *testing.T, s subject) {
	user := newUser(t, s)
	if err := s.repo.DeleteForUser(t.Context(), user); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}

	err := s.repo.Upsert(t.Context(), stateOf(t, user, s.now().Add(-10*time.Second), aTrack(), aTrack()))
	_, got := s.repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert stamped before the forget = %v, want ErrStaleQueueWrite", err)
	}
	if !errors.Is(got, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after the refused save = %v, want ErrQueueStateNotFound", got)
	}
}

func contractUsersAreIsolated(t *testing.T, s subject) {
	mine, theirs := newUser(t, s), newUser(t, s)
	if err := s.repo.Upsert(t.Context(), stateOf(t, mine, s.now(), aTrack(), aTrack())); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	if _, err := s.repo.GetForUser(t.Context(), theirs); !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("another user's GetForUser = %v, want ErrQueueStateNotFound", err)
	}
	if err := s.repo.DeleteForUser(t.Context(), theirs); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}
	if _, err := s.repo.GetForUser(t.Context(), mine); err != nil {
		t.Fatalf("deleting another user's state removed mine: %v", err)
	}
}

func contractSaveInsideTheEraseGraceIsRefused(t *testing.T, s subject) {
	user := newUser(t, s)
	if err := s.repo.DeleteForUser(t.Context(), user); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}
	s.ageErasure(t, user, erasureSaveGrace-2*time.Second)

	err := s.repo.Upsert(t.Context(), stateOf(t, user, s.now(), aTrack(), aTrack()))
	_, got := s.repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert stamped inside the grace = %v, want ErrStaleQueueWrite", err)
	}
	if !errors.Is(got, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after the refused save = %v, want ErrQueueStateNotFound", got)
	}
}

func contractSaveAfterTheEraseGraceApplies(t *testing.T, s subject) {
	user := newUser(t, s)
	if err := s.repo.DeleteForUser(t.Context(), user); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}
	s.ageErasure(t, user, erasureSaveGrace+2*time.Second)
	want := stateOf(t, user, s.now(), aTrack(), aTrack())

	if err := s.repo.Upsert(t.Context(), want); err != nil {
		t.Fatalf("Upsert stamped after the grace = %v, want it applied", err)
	}
	got, err := s.repo.GetForUser(t.Context(), user)
	if err != nil || !slices.Equal(got.TrackIds, want.TrackIds) {
		t.Fatalf("GetForUser after the save = (%+v, %v), want the saved tracks %v", got, err, want.TrackIds)
	}
}
