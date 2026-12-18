package contracttest

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"errors"
	"slices"
	"testing"
	"time"
)

type QueueStateSubject struct {
	Repo       ports.QueueStateRepository
	Now        clock.Func
	AgeErasure func(t *testing.T, user ids.UserId, by time.Duration)
	Forget     func(t *testing.T, user ids.UserId)
}

const (
	erasureSaveGrace  = 3 * time.Second
	graceMargin       = 2 * time.Second
	savedBeforeForget = 10 * time.Second
)

func QueueStateRepositoryContract(t *testing.T, newSubject func(t *testing.T) QueueStateSubject) {
	t.Helper()
	contract := map[string]func(t *testing.T, s QueueStateSubject){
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
		"a batch erase erases each owner once and only those":            contractBatchEraseErasesEachOwner,
		"an empty batch erase is fine":                                   contractEmptyBatchEraseIsFine,
	}
	for name, check := range contract {
		t.Run(name, func(t *testing.T) { check(t, newSubject(t)) })
	}
}

func newUser(t *testing.T, s QueueStateSubject) ids.UserId {
	t.Helper()
	user := ids.NewUserId(ids.Real())
	t.Cleanup(func() { s.Forget(t, user) })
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

func contractUnknownUserIsNotFound(t *testing.T, s QueueStateSubject) {
	_, err := s.Repo.GetForUser(t.Context(), newUser(t, s))
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser = %v, want ErrQueueStateNotFound", err)
	}
}

func contractSavedStateReadsBackWhole(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	want := stateOf(t, user, s.Now(), aTrack(), aTrack(), aTrack())

	if err := s.Repo.Upsert(t.Context(), want); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	got, err := s.Repo.GetForUser(t.Context(), user)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if !slices.Equal(got.TrackIds, want.TrackIds) || got.CurrentIdx != want.CurrentIdx || got.PositionMs != want.PositionMs ||
		got.Shuffled != want.Shuffled || got.RepeatMode != want.RepeatMode || got.SourceId != want.SourceId {
		t.Fatalf("read back %+v, want %+v", got, want)
	}
}

func contractNewerSaveReplaces(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	now := s.Now()
	first := stateOf(t, user, now.Add(-time.Second), aTrack(), aTrack())
	second := stateOf(t, user, now, aTrack(), aTrack(), aTrack())

	for _, state := range []*domain.QueueState{first, second} {
		if err := s.Repo.Upsert(t.Context(), state); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
	}
	got, _ := s.Repo.GetForUser(t.Context(), user)

	if !slices.Equal(got.TrackIds, second.TrackIds) {
		t.Fatalf("stored tracks %v, want the newer save %v", got.TrackIds, second.TrackIds)
	}
}

func contractOlderSaveIsStale(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	now := s.Now()
	stored := stateOf(t, user, now, aTrack(), aTrack())
	older := stateOf(t, user, now.Add(-time.Minute), aTrack(), aTrack(), aTrack())
	if err := s.Repo.Upsert(t.Context(), stored); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	err := s.Repo.Upsert(t.Context(), older)
	got, _ := s.Repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(older) = %v, want ErrStaleQueueWrite", err)
	}
	if !slices.Equal(got.TrackIds, stored.TrackIds) {
		t.Fatalf("a refused save changed the stored tracks to %v", got.TrackIds)
	}
}

func contractPositionMoves(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	tracks := []domain.TrackID{aTrack(), aTrack(), aTrack()}
	if err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now().Add(-time.Second), tracks...)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: 2, CurrentTrackId: tracks[2], PositionMs: 9000}, s.Now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	if err := s.Repo.UpdatePosition(t.Context(), position); err != nil {
		t.Fatalf("UpdatePosition: %v", err)
	}
	got, _ := s.Repo.GetForUser(t.Context(), user)

	if got.CurrentIdx != 2 || got.PositionMs != 9000 || !slices.Equal(got.TrackIds, tracks) {
		t.Fatalf("after UpdatePosition got %+v, want idx 2, 9000ms and the same tracks", got)
	}
}

func contractPositionTrackMismatch(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	tracks := []domain.TrackID{aTrack(), aTrack()}
	if err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now().Add(-time.Second), tracks...)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: 0, CurrentTrackId: tracks[1], PositionMs: 1}, s.Now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	if err := s.Repo.UpdatePosition(t.Context(), position); !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition = %v, want ErrQueuePositionMismatch", err)
	}
}

func contractPositionPastTheEnd(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	tracks := []domain.TrackID{aTrack(), aTrack()}
	if err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now().Add(-time.Second), tracks...)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: len(tracks), CurrentTrackId: tracks[1], PositionMs: 1}, s.Now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	err = s.Repo.UpdatePosition(t.Context(), position)

	if !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition = %v, want ErrQueuePositionMismatch", err)
	}
}

func contractPositionWithoutState(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{UserId: user, CurrentIdx: 0, CurrentTrackId: aTrack(), PositionMs: 1}, s.Now())
	if err != nil {
		t.Fatalf("build a position: %v", err)
	}

	if err := s.Repo.UpdatePosition(t.Context(), position); !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition = %v, want ErrQueuePositionMismatch", err)
	}
}

func contractDeleteIsIdempotent(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	if err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now(), aTrack(), aTrack())); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	for range 2 {
		if err := s.Repo.DeleteForUser(t.Context(), user); err != nil {
			t.Fatalf("DeleteForUser: %v", err)
		}
	}
	_, err := s.Repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after delete = %v, want ErrQueueStateNotFound", err)
	}
}

func contractSaveBeforeForgetStaysGone(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	if err := s.Repo.DeleteForUser(t.Context(), user); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}

	err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now().Add(-savedBeforeForget), aTrack(), aTrack()))
	_, got := s.Repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert stamped before the forget = %v, want ErrStaleQueueWrite", err)
	}
	if !errors.Is(got, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after the refused save = %v, want ErrQueueStateNotFound", got)
	}
}

func contractUsersAreIsolated(t *testing.T, s QueueStateSubject) {
	mine, theirs := newUser(t, s), newUser(t, s)
	if err := s.Repo.Upsert(t.Context(), stateOf(t, mine, s.Now(), aTrack(), aTrack())); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	if _, err := s.Repo.GetForUser(t.Context(), theirs); !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("another user's GetForUser = %v, want ErrQueueStateNotFound", err)
	}
	if err := s.Repo.DeleteForUser(t.Context(), theirs); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}
	if _, err := s.Repo.GetForUser(t.Context(), mine); err != nil {
		t.Fatalf("deleting another user's state removed mine: %v", err)
	}
}

func contractSaveInsideTheEraseGraceIsRefused(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	if err := s.Repo.DeleteForUser(t.Context(), user); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}
	s.AgeErasure(t, user, erasureSaveGrace-graceMargin)

	err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now(), aTrack(), aTrack()))
	_, got := s.Repo.GetForUser(t.Context(), user)

	if !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert stamped inside the grace = %v, want ErrStaleQueueWrite", err)
	}
	if !errors.Is(got, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after the refused save = %v, want ErrQueueStateNotFound", got)
	}
}

func contractSaveAfterTheEraseGraceApplies(t *testing.T, s QueueStateSubject) {
	user := newUser(t, s)
	if err := s.Repo.DeleteForUser(t.Context(), user); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}
	s.AgeErasure(t, user, erasureSaveGrace+graceMargin)
	want := stateOf(t, user, s.Now(), aTrack(), aTrack())

	if err := s.Repo.Upsert(t.Context(), want); err != nil {
		t.Fatalf("Upsert stamped after the grace = %v, want it applied", err)
	}
	got, err := s.Repo.GetForUser(t.Context(), user)
	if err != nil || !slices.Equal(got.TrackIds, want.TrackIds) {
		t.Fatalf("GetForUser after the save = (%+v, %v), want the saved tracks %v", got, err, want.TrackIds)
	}
}

func contractBatchEraseErasesEachOwner(t *testing.T, s QueueStateSubject) {
	first, second, kept := newUser(t, s), newUser(t, s), newUser(t, s)
	for _, user := range []ids.UserId{first, second, kept} {
		if err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now(), aTrack(), aTrack())); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
	}

	if err := s.Repo.DeleteForUsers(t.Context(), []ids.UserId{first, second, first}); err != nil {
		t.Fatalf("DeleteForUsers: %v", err)
	}

	for _, user := range []ids.UserId{first, second} {
		if _, err := s.Repo.GetForUser(t.Context(), user); !errors.Is(err, domain.ErrQueueStateNotFound) {
			t.Errorf("GetForUser(erased %s) = %v, want ErrQueueStateNotFound", user, err)
		}
		err := s.Repo.Upsert(t.Context(), stateOf(t, user, s.Now().Add(-savedBeforeForget), aTrack(), aTrack()))
		if !errors.Is(err, domain.ErrStaleQueueWrite) {
			t.Errorf("Upsert stamped before the batch erase = %v, want ErrStaleQueueWrite", err)
		}
	}
	if _, err := s.Repo.GetForUser(t.Context(), kept); err != nil {
		t.Errorf("GetForUser(an owner outside the batch) = %v, want its state kept", err)
	}
}

func contractEmptyBatchEraseIsFine(t *testing.T, s QueueStateSubject) {
	if err := s.Repo.DeleteForUsers(t.Context(), nil); err != nil {
		t.Fatalf("DeleteForUsers(none) = %v, want nil", err)
	}
}
