package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"slices"
	"testing"
	"time"
)

type RunningJobsUnderTest interface {
	JobQueueUnderTest
	ports.RunningJobFinder
	ports.AttemptFinder
}

const (
	plentyOfRunning = 100
	newerWait       = time.Hour
	olderWait       = 2 * time.Hour
)

func findRunning(t *testing.T, r RunningJobsUnderTest, userID ids.UserId, limit int) []core.RunningJob {
	t.Helper()
	found, _, err := r.FindRunning(context.Background(), userID, limit)
	if err != nil {
		t.Fatalf("FindRunning: %v", err)
	}
	return found
}

func wantRunning(t *testing.T, r RunningJobsUnderTest, userID ids.UserId, want ...ids.TrackId) {
	t.Helper()
	found := findRunning(t, r, userID, plentyOfRunning)
	got := make([]ids.TrackId, len(found))
	for i, job := range found {
		got[i] = job.TrackID
	}
	if !slices.Equal(got, want) {
		t.Errorf("FindRunning = %v, want %v", got, want)
	}
}

func enqueueKind(t *testing.T, q JobQueueUnderTest, trackID ids.TrackId, kind core.JobKind, delay time.Duration) {
	t.Helper()
	if err := q.Enqueue(context.Background(), trackID, kind, delay); err != nil {
		t.Fatalf("Enqueue %s: %v", kind, err)
	}
}

func contractTheRunningJobComesFirstWithItsClaimThenTheOldestQueued(t *testing.T, r RunningJobsUnderTest) {
	userID := contractIDs.NewUserId()
	running := enqueued(t, r, userID)
	job := claim(t, r)
	newer, older := r.AddTrack(t, userID), r.AddTrack(t, userID)
	enqueueKind(t, r, newer, core.JobKindAcquire, -newerWait)
	enqueueKind(t, r, older, core.JobKindAcquire, -olderWait)

	wantRunning(t, r, userID, running, older, newer)
	if found := findRunning(t, r, userID, plentyOfRunning); len(found) > 0 && found[0].ClaimNumber != job.ClaimNumber {
		t.Errorf("claim number of the running job = %d, want %d", found[0].ClaimNumber, job.ClaimNumber)
	}
}

func contractAnotherPersonsJobIsNotFound(t *testing.T, r RunningJobsUnderTest) {
	mine, theirs := contractIDs.NewUserId(), contractIDs.NewUserId()
	myTrack := enqueued(t, r, mine)
	theirTrack := enqueued(t, r, theirs)

	wantRunning(t, r, mine, myTrack)
	wantRunning(t, r, theirs, theirTrack)
}

func contractAJobWaitingForItsNextTryIsStillFound(t *testing.T, r RunningJobsUnderTest) {
	userID := contractIDs.NewUserId()
	trackID := enqueued(t, r, userID)
	job := claim(t, r)
	if err := r.Release(context.Background(), trackID, job.ClaimNumber, time.Hour, core.ReleaseClean); err != nil {
		t.Fatalf("Release: %v", err)
	}

	wantRunning(t, r, userID, trackID)
}

func contractATrackThatEndedIsNotFoundEvenBeforeItsJobIsSettled(t *testing.T, r RunningJobsUnderTest) {
	userID := contractIDs.NewUserId()
	ready, failed, waiting := enqueued(t, r, userID), enqueued(t, r, userID), enqueued(t, r, userID)
	r.MarkReady(t, ready)
	r.MarkFailed(t, failed)

	wantRunning(t, r, userID, waiting)
}

func contractARequestedReplacementIsFoundUntilItIsSettled(t *testing.T, r RunningJobsUnderTest) {
	userID := contractIDs.NewUserId()
	trackID := r.AddTrack(t, userID)
	r.MarkReady(t, trackID)
	enqueueKind(t, r, trackID, core.JobKindReplace, 0)
	job := claim(t, r)
	wantRunning(t, r, userID, trackID)

	if err := r.Settle(context.Background(), trackID, job.ClaimNumber); err != nil {
		t.Fatalf("Settle: %v", err)
	}

	wantRunning(t, r, userID)
}

func contractAQuietUpgradeIsNotFound(t *testing.T, r RunningJobsUnderTest) {
	userID := contractIDs.NewUserId()
	upgraded := r.AddTrack(t, userID)
	r.MarkReady(t, upgraded)
	enqueueKind(t, r, upgraded, core.JobKindUpgrade, 0)
	waiting := enqueued(t, r, userID)

	wantRunning(t, r, userID, waiting)
}

func contractTheRunningJobsAreBoundedByTheLimit(t *testing.T, r RunningJobsUnderTest) {
	userID := contractIDs.NewUserId()
	for range 3 {
		enqueued(t, r, userID)
	}

	enqueued(t, r, contractIDs.NewUserId())

	found, total, err := r.FindRunning(context.Background(), userID, 2)

	if err != nil || len(found) != 2 || total != 3 {
		t.Errorf("FindRunning with limit 2 = %d jobs of %d, %v, want 2 of this person's 3", len(found), total, err)
	}
}

func contractAPersonWithoutJobsHasNoneInTotal(t *testing.T, r RunningJobsUnderTest) {
	found, total, err := r.FindRunning(context.Background(), contractIDs.NewUserId(), plentyOfRunning)

	if err != nil || len(found) != 0 || total != 0 {
		t.Errorf("FindRunning = %d jobs of %d, %v, want none", len(found), total, err)
	}
}

func wantAttempt(t *testing.T, r RunningJobsUnderTest, trackID ids.TrackId, when string, want core.Attempt) {
	t.Helper()
	got, err := r.AttemptOf(context.Background(), trackID)
	if err != nil || got != want {
		t.Errorf("AttemptOf %s = %+v, %v, want %+v", when, got, err, want)
	}
}

func contractAJobIsNamedByTheClaimItGetsOrHolds(t *testing.T, r RunningJobsUnderTest) {
	trackID := enqueued(t, r, contractIDs.NewUserId())
	wantAttempt(t, r, trackID, "of a queued job", core.Attempt{Number: 1, IsRunning: true})

	first := claim(t, r)
	wantAttempt(t, r, trackID, "of a claimed job", core.Attempt{Number: int(first.ClaimNumber), IsRunning: true})

	if err := r.Release(context.Background(), trackID, first.ClaimNumber, 0, core.ReleaseClean); err != nil {
		t.Fatalf("Release: %v", err)
	}
	wantAttempt(t, r, trackID, "between two tries", core.Attempt{Number: int(first.ClaimNumber) + 1, IsRunning: true})
}

func contractAQuietUpgradeIsNamedAndDoesNotRun(t *testing.T, r RunningJobsUnderTest) {
	trackID := r.AddTrack(t, contractIDs.NewUserId())
	r.MarkReady(t, trackID)
	enqueueKind(t, r, trackID, core.JobKindUpgrade, 0)
	if _, err := r.ClaimUpgrade(context.Background(), contractLease); err != nil {
		t.Fatalf("ClaimUpgrade: %v", err)
	}

	wantAttempt(t, r, trackID, "of a claimed upgrade", core.Attempt{Number: 1})
}

func contractATrackWithoutAJobHasNoAttempt(t *testing.T, r RunningJobsUnderTest) {
	wantAttempt(t, r, ids.NewTrackId(), "of a track with no job", core.Attempt{})
}

var runningCases = []struct {
	name string
	run  func(*testing.T, RunningJobsUnderTest)
}{
	{"the running job comes first with its claim, then the oldest queued", contractTheRunningJobComesFirstWithItsClaimThenTheOldestQueued},
	{"another person's job is not found", contractAnotherPersonsJobIsNotFound},
	{"a job waiting for its next try is still found", contractAJobWaitingForItsNextTryIsStillFound},
	{"a track that ended is not found, even before its job is settled", contractATrackThatEndedIsNotFoundEvenBeforeItsJobIsSettled},
	{"a requested replacement is found until it is settled", contractARequestedReplacementIsFoundUntilItIsSettled},
	{"a quiet upgrade is not found", contractAQuietUpgradeIsNotFound},
	{"the running jobs are bounded by the limit, and their total is not", contractTheRunningJobsAreBoundedByTheLimit},
	{"a person without jobs has none in total", contractAPersonWithoutJobsHasNoneInTotal},
	{"a job is named by the claim it gets or holds", contractAJobIsNamedByTheClaimItGetsOrHolds},
	{"a quiet upgrade is named and does not run", contractAQuietUpgradeIsNamedAndDoesNotRun},
	{"a track without a job has no attempt", contractATrackWithoutAJobHasNoAttempt},
}

func RunningJobsContract(t *testing.T, newFinder func(t *testing.T) RunningJobsUnderTest) {
	for _, c := range runningCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newFinder(t)) })
	}
}
