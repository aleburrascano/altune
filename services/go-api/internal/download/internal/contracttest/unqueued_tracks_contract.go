package contracttest

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/ids"
	"context"
	"slices"
	"testing"
	"time"
)

type UnqueuedTracksUnderTest interface {
	ports.UnqueuedTrackFinder
	Enqueue(ctx context.Context, trackID ids.TrackId, kind domain.JobKind, delay time.Duration) error
	Now() time.Time
	AddPendingWithoutJob(t *testing.T, userID ids.UserId, age time.Duration) ids.TrackId
	AddFailedWithoutJob(t *testing.T, userID ids.UserId, age time.Duration) ids.TrackId
}

const unqueuedCutoff = time.Minute

func findUnqueued(t *testing.T, u UnqueuedTracksUnderTest, limit int) []domain.UnqueuedTrack {
	t.Helper()
	found, err := u.FindUnqueued(context.Background(), u.Now().Add(-unqueuedCutoff), limit)
	if err != nil {
		t.Fatalf("FindUnqueued: %v", err)
	}
	return found
}

func trackIDsOf(found []domain.UnqueuedTrack) []ids.TrackId {
	out := make([]ids.TrackId, len(found))
	for i, f := range found {
		out[i] = f.TrackID
	}
	return out
}

func contractAPendingTrackWithNoJobIsFoundWithItsUser(t *testing.T, u UnqueuedTracksUnderTest) {
	userID := contractIDs.NewUserId()
	trackID := u.AddPendingWithoutJob(t, userID, time.Hour)

	found := findUnqueued(t, u, 1000)

	if !slices.Contains(trackIDsOf(found), trackID) {
		t.Fatalf("FindUnqueued = %v, want it to hold track %s", found, trackID)
	}
	for _, f := range found {
		if f.TrackID == trackID && f.UserID != userID {
			t.Errorf("user of track %s = %s, want %s", trackID, f.UserID, userID)
		}
	}
}

func contractAPendingTrackStartedInsideTheGraceIsLeftAlone(t *testing.T, u UnqueuedTracksUnderTest) {
	trackID := u.AddPendingWithoutJob(t, contractIDs.NewUserId(), 0)

	if found := findUnqueued(t, u, 1000); slices.Contains(trackIDsOf(found), trackID) {
		t.Errorf("FindUnqueued = %v, want a track started just now left to its own Schedule", found)
	}
}

func contractATrackWithAJobIsNotFound(t *testing.T, u UnqueuedTracksUnderTest) {
	trackID := u.AddPendingWithoutJob(t, contractIDs.NewUserId(), time.Hour)
	if err := u.Enqueue(context.Background(), trackID, domain.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	if found := findUnqueued(t, u, 1000); slices.Contains(trackIDsOf(found), trackID) {
		t.Errorf("FindUnqueued = %v, want a queued track left out", found)
	}
}

func contractAFailedTrackWithNoJobIsNotFound(t *testing.T, u UnqueuedTracksUnderTest) {
	trackID := u.AddFailedWithoutJob(t, contractIDs.NewUserId(), time.Hour)

	if found := findUnqueued(t, u, 1000); slices.Contains(trackIDsOf(found), trackID) {
		t.Errorf("FindUnqueued = %v, want a failed track left out", found)
	}
}

func contractTheFindIsBoundedByTheLimit(t *testing.T, u UnqueuedTracksUnderTest) {
	for range 3 {
		u.AddPendingWithoutJob(t, contractIDs.NewUserId(), time.Hour)
	}

	if found := findUnqueued(t, u, 2); len(found) != 2 {
		t.Errorf("FindUnqueued with limit 2 = %d tracks, want 2", len(found))
	}
}

var unqueuedCases = []struct {
	name string
	run  func(*testing.T, UnqueuedTracksUnderTest)
}{
	{"a pending track with no job is found with its user", contractAPendingTrackWithNoJobIsFoundWithItsUser},
	{"a pending track started inside the grace is left alone", contractAPendingTrackStartedInsideTheGraceIsLeftAlone},
	{"a track with a job is not found", contractATrackWithAJobIsNotFound},
	{"a failed track with no job is not found", contractAFailedTrackWithNoJobIsNotFound},
	{"the find is bounded by the limit", contractTheFindIsBoundedByTheLimit},
}

func UnqueuedTracksContract(t *testing.T, newFinder func(t *testing.T) UnqueuedTracksUnderTest) {
	for _, c := range unqueuedCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newFinder(t)) })
	}
}
