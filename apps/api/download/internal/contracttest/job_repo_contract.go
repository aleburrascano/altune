package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/correlation"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

type JobQueueUnderTest interface {
	ports.DownloadQueue
	AddTrack(t *testing.T, userID ids.UserId) ids.TrackId
	DeleteTrack(t *testing.T, trackID ids.TrackId)
	ExpireLease(t *testing.T, trackID ids.TrackId)
	MarkReady(t *testing.T, trackID ids.TrackId)
	MarkFailed(t *testing.T, trackID ids.TrackId)
	FailRequeues(t *testing.T)
	Status(t *testing.T, trackID ids.TrackId) core.TrackStatus
}

const contractLease = time.Minute

func enqueued(t *testing.T, q JobQueueUnderTest, userID ids.UserId) ids.TrackId {
	t.Helper()
	trackID := q.AddTrack(t, userID)
	enqueueAcquire(t, q, trackID)
	return trackID
}

func enqueueAcquire(t *testing.T, q JobQueueUnderTest, trackID ids.TrackId) {
	t.Helper()
	if err := q.Enqueue(context.Background(), trackID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue acquire: %v", err)
	}
}

func claim(t *testing.T, q JobQueueUnderTest) core.Job {
	t.Helper()
	job, err := q.Claim(context.Background(), contractLease)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	return job
}

func wantNothingToClaim(t *testing.T, q JobQueueUnderTest, when string) {
	t.Helper()
	if job, err := q.Claim(context.Background(), contractLease); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim %s = %+v, %v, want ErrNoJobAvailable", when, job, err)
	}
}

func wantLeaseLost(t *testing.T, op string, err error) {
	t.Helper()
	if !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("%s = %v, want ErrLeaseLost", op, err)
	}
}

func contractClaimOnAnEmptyQueueFindsNothing(t *testing.T, q JobQueueUnderTest) {
	wantNothingToClaim(t, q, "on an empty queue")
}

func contractAnEnqueuedJobIsClaimedOnceWithItsTrackUserAndKind(t *testing.T, q JobQueueUnderTest) {
	userID := contractIDs.NewUserId()
	trackID := enqueued(t, q, userID)

	job := claim(t, q)

	if job.TrackID != trackID || job.UserID != userID || job.Kind != core.JobKindAcquire || job.Run != 1 {
		t.Errorf("Claim = %+v, want track %s user %s kind acquire run 1", job, trackID, userID)
	}
	wantNothingToClaim(t, q, "while the lease is live")
}

func contractAJobEnqueuedWithADelayIsNotClaimableYet(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	if err := q.Enqueue(ctx, trackID, core.JobKindAcquire, time.Hour); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	wantNothingToClaim(t, q, "before the delay elapsed")
}

func contractALapsedLeaseIsReclaimedUnderANewClaim(t *testing.T, q JobQueueUnderTest) {
	trackID := enqueued(t, q, contractIDs.NewUserId())
	first := claim(t, q)

	q.ExpireLease(t, trackID)
	second := claim(t, q)

	if second.TrackID != trackID || second.ClaimNumber == first.ClaimNumber {
		t.Errorf("reclaim = %+v, want the same track under a claim number other than %v", second, first.ClaimNumber)
	}
}

func contractAZombiesHeartbeatReleaseAndSettleFailAndLeaveTheNewOwnerAlone(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	zombie := claim(t, q)
	q.ExpireLease(t, trackID)
	owner := claim(t, q)

	wantLeaseLost(t, "zombie Heartbeat", q.Heartbeat(ctx, trackID, zombie.ClaimNumber, contractLease))
	wantLeaseLost(t, "zombie Release", q.Release(ctx, trackID, zombie.ClaimNumber, 0, core.ReleaseUnjudged))
	wantLeaseLost(t, "zombie Settle", q.Settle(ctx, trackID, zombie.ClaimNumber))

	if err := q.Heartbeat(ctx, trackID, owner.ClaimNumber, contractLease); err != nil {
		t.Errorf("owner Heartbeat = %v, want nil", err)
	}
	if err := q.Settle(ctx, trackID, owner.ClaimNumber); err != nil {
		t.Errorf("owner Settle = %v, want nil", err)
	}
}

func contractHeartbeatWithTheOwningClaimKeepsTheLeaseLive(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	job := claim(t, q)

	if err := q.Heartbeat(ctx, trackID, job.ClaimNumber, time.Hour); err != nil {
		t.Fatalf("Heartbeat = %v, want nil", err)
	}

	wantNothingToClaim(t, q, "after a heartbeat")
}

func contractHeartbeatWithAnotherClaimIsLeaseLost(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	job := claim(t, q)

	wantLeaseLost(t, "Heartbeat with a stale claim", q.Heartbeat(ctx, trackID, job.ClaimNumber+1, contractLease))
}

func contractHeartbeatAfterTheLeaseExpiredIsLeaseLostEvenWithTheOwningClaim(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	job := claim(t, q)

	q.ExpireLease(t, trackID)

	wantLeaseLost(t, "Heartbeat after expiry", q.Heartbeat(ctx, trackID, job.ClaimNumber, contractLease))
}

func contractHeartbeatAfterSettleIsLeaseLost(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	job := claim(t, q)
	if err := q.Settle(ctx, trackID, job.ClaimNumber); err != nil {
		t.Fatalf("Settle: %v", err)
	}

	wantLeaseLost(t, "Heartbeat after Settle", q.Heartbeat(ctx, trackID, job.ClaimNumber, contractLease))
}

func contractReleaseWithADelayHidesTheJobAndReleaseWithoutOneReturnsIt(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	job := claim(t, q)

	if err := q.Release(ctx, trackID, job.ClaimNumber, time.Hour, core.ReleaseUnjudged); err != nil {
		t.Fatalf("Release with a delay = %v, want nil", err)
	}
	wantNothingToClaim(t, q, "before the release delay elapsed")

	if err := q.Release(ctx, trackID, job.ClaimNumber, 0, core.ReleaseUnjudged); err != nil {
		t.Fatalf("Release without a delay = %v, want nil", err)
	}
	if again := claim(t, q); again.TrackID != trackID {
		t.Errorf("Claim after Release = %+v, want track %s", again, trackID)
	}
}

func contractAnEnqueueOverALiveLeaseKeepsTheOwnersLeaseAndClaim(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	owner := claim(t, q)

	enqueueAcquire(t, q, trackID)

	wantNothingToClaim(t, q, "while the owner's lease is live")
	if err := q.Heartbeat(ctx, trackID, owner.ClaimNumber, contractLease); err != nil {
		t.Errorf("owner Heartbeat after the re-enqueue = %v, want nil", err)
	}
}

func contractSettleAfterAnEnqueueOverALiveLeaseLeavesTheJobClaimable(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	owner := claim(t, q)
	enqueueAcquire(t, q, trackID)

	if err := q.Settle(ctx, trackID, owner.ClaimNumber); err != nil {
		t.Fatalf("owner Settle = %v, want nil", err)
	}

	if next := claim(t, q); next.TrackID != trackID {
		t.Errorf("Claim = %+v, want the re-enqueued track %s", next, trackID)
	}
}

func contractSettleAfterAnEnqueueOverALiveLeaseOfATrackNowReadyRunsNothingMore(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	owner := claim(t, q)
	enqueueAcquire(t, q, trackID)
	q.MarkReady(t, trackID)

	if err := q.Settle(ctx, trackID, owner.ClaimNumber); err != nil {
		t.Fatalf("owner Settle = %v, want nil", err)
	}

	wantNothingToClaim(t, q, "after the owner settled a track that is ready")
}

func contractSettleOfAJobWhoseTrackIsStillPendingLeavesItClaimable(t *testing.T, q JobQueueUnderTest) {
	trackID := enqueued(t, q, contractIDs.NewUserId())
	owner := claim(t, q)

	if err := q.Settle(context.Background(), trackID, owner.ClaimNumber); err != nil {
		t.Fatalf("owner Settle = %v, want nil", err)
	}

	if next := claim(t, q); next.TrackID != trackID || next.Run != owner.Run+1 || next.ClaimNumber == owner.ClaimNumber {
		t.Errorf("Claim after settling a pending track = %+v, want track %s again as run %d under a new claim", next, trackID, owner.Run+1)
	}
}

func contractAnAcquireOfAFailedTrackMarksItPendingAndIsClaimed(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	q.MarkFailed(t, trackID)

	enqueueAcquire(t, q, trackID)

	if got := q.Status(t, trackID); got != core.TrackPending {
		t.Errorf("status after an acquire was enqueued = %s, want pending", got)
	}
	if job := claim(t, q); job.TrackID != trackID {
		t.Errorf("Claim = %+v, want the requeued track %s", job, trackID)
	}
}

func contractAnAcquireOfAReadyTrackIsAcceptedAndQueuesNothing(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	q.MarkReady(t, trackID)

	enqueueAcquire(t, q, trackID)

	if got := q.Status(t, trackID); got != core.TrackReady {
		t.Errorf("status after an acquire was enqueued = %s, want ready", got)
	}
	wantNothingToClaim(t, q, "after an acquire of a ready track")
}

func contractAnAcquireOfATrackNoLongerPendingIsNotClaimed(t *testing.T, q JobQueueUnderTest) {
	trackID := enqueued(t, q, contractIDs.NewUserId())

	q.MarkFailed(t, trackID)

	wantNothingToClaim(t, q, "after the track of a queued acquire failed")
}

func contractAReplaceOfAReadyTrackIsClaimed(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	q.MarkReady(t, trackID)

	if err := q.Enqueue(context.Background(), trackID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace: %v", err)
	}

	if job := claim(t, q); job.TrackID != trackID || job.Kind != core.JobKindReplace {
		t.Errorf("Claim = %+v, want the replace of track %s", job, trackID)
	}
}

func contractAnAcquireOfATrackNoLongerPendingDoesNotHoldBackAnUpgrade(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	userID := contractIDs.NewUserId()
	stale := enqueued(t, q, userID)
	q.MarkFailed(t, stale)
	upgraded := q.AddTrack(t, userID)
	q.MarkReady(t, upgraded)
	if err := q.Enqueue(ctx, upgraded, core.JobKindUpgrade, 0); err != nil {
		t.Fatalf("Enqueue upgrade: %v", err)
	}

	if job, err := q.ClaimUpgrade(ctx, contractLease); err != nil || job.TrackID != upgraded {
		t.Errorf("ClaimUpgrade = %+v, %v, want the upgrade of track %s", job, err, upgraded)
	}
}

func contractAnEnqueueOfAnotherKindOverALiveLeaseConflicts(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	claim(t, q)

	if err := q.Enqueue(ctx, trackID, core.JobKindReplace, 0); !errors.Is(err, core.ErrJobKindConflict) {
		t.Errorf("Enqueue replace over a running acquire = %v, want ErrJobKindConflict", err)
	}
}

func contractAnEnqueueOverALapsedLeaseShutsOutTheStaleWorkerAndKeepsTheNewJob(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	stale := claim(t, q)
	q.ExpireLease(t, trackID)

	enqueueAcquire(t, q, trackID)

	wantLeaseLost(t, "stale Heartbeat", q.Heartbeat(ctx, trackID, stale.ClaimNumber, contractLease))
	wantLeaseLost(t, "stale Release", q.Release(ctx, trackID, stale.ClaimNumber, time.Hour, core.ReleaseUnjudged))
	wantLeaseLost(t, "stale Settle", q.Settle(ctx, trackID, stale.ClaimNumber))
	fresh := claim(t, q)
	if fresh.TrackID != trackID || fresh.ClaimNumber == stale.ClaimNumber || fresh.Run != 1 {
		t.Errorf("Claim after the stale calls = %+v, want the new job under a new claim number at run 1 (stale claim %v)", fresh, stale.ClaimNumber)
	}
}

func contractAStaleSettleAfterPriorClaimsAndAReenqueueIsLeaseLost(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	var stale core.Job
	for range 3 {
		stale = claim(t, q)
		q.ExpireLease(t, trackID)
	}

	enqueueAcquire(t, q, trackID)

	wantLeaseLost(t, "stale Settle", q.Settle(ctx, trackID, stale.ClaimNumber))
	if fresh := claim(t, q); fresh.Run != 1 {
		t.Errorf("Run after the re-enqueue = %d, want a new run at 1", fresh.Run)
	}
}

func contractClaimPrefersTheUserWithNoLiveLease(t *testing.T, q JobQueueUnderTest) {
	busyUser := contractIDs.NewUserId()
	idleUser := contractIDs.NewUserId()
	busyFirst := enqueued(t, q, busyUser)
	busySecond := enqueued(t, q, busyUser)
	idleLast := enqueued(t, q, idleUser)

	if first := claim(t, q); first.TrackID != busyFirst {
		t.Fatalf("first Claim = %s, want the earliest %s", first.TrackID, busyFirst)
	}

	if second := claim(t, q); second.TrackID != idleLast {
		t.Errorf("second Claim = %s, want the idle user's %s ahead of the busy user's %s", second.TrackID, idleLast, busySecond)
	}
}

func contractCorrelationID(t *testing.T, raw string) correlation.ID {
	t.Helper()
	id, err := correlation.Parse(raw)
	if err != nil {
		t.Fatalf("correlation.Parse(%q): %v", raw, err)
	}
	return id
}

func contractABatchQueuesEveryTrackAndNamesTheOnesItRefuses(t *testing.T, q JobQueueUnderTest) {
	userID := contractIDs.NewUserId()
	replacing := q.AddTrack(t, userID)
	if err := q.Enqueue(context.Background(), replacing, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace: %v", err)
	}
	claim(t, q)
	first, second := q.AddTrack(t, userID), q.AddTrack(t, userID)

	refused, err := q.EnqueueAll(context.Background(), []ids.TrackId{first, replacing, second}, core.JobKindAcquire)
	if err != nil {
		t.Fatalf("EnqueueAll: %v", err)
	}

	if len(refused) != 1 || !errors.Is(refused[replacing], core.ErrJobKindConflict) {
		t.Errorf("refused = %v, want only track %s with ErrJobKindConflict", refused, replacing)
	}
	got := []ids.TrackId{claim(t, q).TrackID, claim(t, q).TrackID}
	if !slices.Contains(got, first) || !slices.Contains(got, second) {
		t.Errorf("claimed %v, want the two tracks the batch accepted: %s and %s", got, first, second)
	}
	wantNothingToClaim(t, q, "after the batch is claimed")
}

func contractEnqueuingADeletedTrackSaysTheTrackIsMissing(t *testing.T, q JobQueueUnderTest) {
	gone := q.AddTrack(t, contractIDs.NewUserId())
	q.DeleteTrack(t, gone)

	for _, kind := range []core.JobKind{core.JobKindAcquire, core.JobKindReplace, core.JobKindUpgrade} {
		if err := q.Enqueue(context.Background(), gone, kind, 0); !errors.Is(err, core.ErrTrackMissing) {
			t.Errorf("Enqueue %s of a deleted track = %v, want ErrTrackMissing", kind, err)
		}
	}
	wantNothingToClaim(t, q, "after enqueuing a deleted track")
}

func contractATrackThatNeverExistedIsMissingToEveryEnqueue(t *testing.T, q JobQueueUnderTest) {
	unknown, kept := contractIDs.NewTrackId(), q.AddTrack(t, contractIDs.NewUserId())

	if err := q.Enqueue(context.Background(), unknown, core.JobKindAcquire, 0); !errors.Is(err, core.ErrTrackMissing) {
		t.Errorf("Enqueue = %v, want ErrTrackMissing", err)
	}
	refused, err := q.EnqueueAll(context.Background(), []ids.TrackId{unknown, kept}, core.JobKindAcquire)
	if err != nil || len(refused) != 1 || !errors.Is(refused[unknown], core.ErrTrackMissing) {
		t.Errorf("EnqueueAll = %v, %v, want only %s refused with ErrTrackMissing", refused, err, unknown)
	}
	if job := claim(t, q); job.TrackID != kept {
		t.Errorf("Claim = track %s, want the kept one %s", job.TrackID, kept)
	}
}

func contractDeletingAClaimedTrackLosesTheLease(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := enqueued(t, q, contractIDs.NewUserId())
	held := claim(t, q).ClaimNumber
	q.DeleteTrack(t, trackID)

	wantLeaseLost(t, "VerifyLease", q.VerifyLease(ctx, trackID, held))
	wantLeaseLost(t, "Heartbeat", q.Heartbeat(ctx, trackID, held, contractLease))
	wantLeaseLost(t, "Release", q.Release(ctx, trackID, held, 0, core.ReleaseUnjudged))
	wantLeaseLost(t, "Settle", q.Settle(ctx, trackID, held))
	wantNothingToClaim(t, q, "after the claimed track was deleted")
}

func contractEnqueuingAnUnknownKindIsRefused(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())

	if err := q.Enqueue(context.Background(), trackID, "unknown", 0); !errors.Is(err, core.ErrRowRefused) {
		t.Errorf("Enqueue of an unknown kind = %v, want ErrRowRefused", err)
	}
	wantNothingToClaim(t, q, "after enqueuing an unknown kind")
}

func contractABatchNamesTheDeletedTrackAndQueuesTheRest(t *testing.T, q JobQueueUnderTest) {
	gone, kept := q.AddTrack(t, contractIDs.NewUserId()), q.AddTrack(t, contractIDs.NewUserId())
	q.DeleteTrack(t, gone)

	refused, err := q.EnqueueAll(context.Background(), []ids.TrackId{gone, kept}, core.JobKindAcquire)

	if err != nil || len(refused) != 1 || !errors.Is(refused[gone], core.ErrTrackMissing) {
		t.Errorf("EnqueueAll = %v, %v, want only the deleted track %s refused with ErrTrackMissing", refused, err, gone)
	}
	if job := claim(t, q); job.TrackID != kept {
		t.Errorf("Claim = track %s, want the kept one %s", job.TrackID, kept)
	}
}

func contractDeletingATrackTakesItsQueuedJobAway(t *testing.T, q JobQueueUnderTest) {
	q.DeleteTrack(t, enqueued(t, q, contractIDs.NewUserId()))

	wantNothingToClaim(t, q, "after the queued track was deleted")
}

func contractABatchOfNothingQueuesNothing(t *testing.T, q JobQueueUnderTest) {
	if refused, err := q.EnqueueAll(context.Background(), nil, core.JobKindAcquire); err != nil || len(refused) != 0 {
		t.Errorf("EnqueueAll of no tracks = %v, %v, want nothing refused", refused, err)
	}
	wantNothingToClaim(t, q, "after an empty batch")
}

func contractTheEnqueuingRequestsCorrelationIDTravelsWithEveryRunOfTheJob(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	want := contractCorrelationID(t, "corr-contract")
	ctx := logging.ContextWithCorrelationID(context.Background(), want)
	if err := q.Enqueue(ctx, trackID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	first := claim(t, q)
	if err := q.Release(context.Background(), trackID, first.ClaimNumber, 0, core.ReleaseUnjudged); err != nil {
		t.Fatalf("Release: %v", err)
	}
	second := claim(t, q)

	if first.CorrelationID != want || second.CorrelationID != want {
		t.Errorf("correlation ids on the first and the retried claim = %q, %q, want %q on both", first.CorrelationID, second.CorrelationID, want)
	}
}

func contractAJobEnqueuedWithoutACorrelationIDClaimsWithAMintedOne(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	old := contractCorrelationID(t, "corr-old")
	if err := q.Enqueue(logging.ContextWithCorrelationID(context.Background(), old), trackID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	first := claim(t, q)
	if err := q.Settle(context.Background(), trackID, first.ClaimNumber); err != nil {
		t.Fatalf("Settle: %v", err)
	}
	enqueueAcquire(t, q, trackID)

	got := claim(t, q).CorrelationID
	if got.IsZero() || got == old {
		t.Errorf("correlation id on a job enqueued without one = %q, want a freshly minted id: the earlier request's %q must not label this one", got, old)
	}
	if _, err := correlation.Parse(got.String()); err != nil {
		t.Errorf("minted correlation id %q does not pass the parser: %v", got, err)
	}
}

func contractAnAcceptedSecondEnqueueOfTheSameKindTakesTheLatestRequestsCorrelationID(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	for _, raw := range []string{"corr-first", "corr-latest"} {
		id := contractCorrelationID(t, raw)
		if err := q.Enqueue(logging.ContextWithCorrelationID(context.Background(), id), trackID, core.JobKindAcquire, 0); err != nil {
			t.Fatalf("Enqueue under %s: %v", id, err)
		}
	}

	if got := claim(t, q).CorrelationID; got != "corr-latest" {
		t.Errorf("correlation id after two accepted enqueues = %q, want the latest request's %q", got, "corr-latest")
	}
}

func contractARefusedEnqueueLeavesTheRunningJobsCorrelationIDAlone(t *testing.T, q JobQueueUnderTest) {
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	if err := q.Enqueue(logging.ContextWithCorrelationID(context.Background(), contractCorrelationID(t, "corr-running")), trackID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	running := claim(t, q)

	err := q.Enqueue(logging.ContextWithCorrelationID(context.Background(), contractCorrelationID(t, "corr-refused")), trackID, core.JobKindReplace, 0)
	if !errors.Is(err, core.ErrJobKindConflict) {
		t.Fatalf("Enqueue of another kind over a live lease = %v, want ErrJobKindConflict", err)
	}
	if err := q.Release(context.Background(), trackID, running.ClaimNumber, 0, core.ReleaseUnjudged); err != nil {
		t.Fatalf("Release: %v", err)
	}

	if got := claim(t, q).CorrelationID; got != "corr-running" {
		t.Errorf("correlation id after a refused enqueue = %q, want the running job's %q", got, "corr-running")
	}
}

func release(t *testing.T, q JobQueueUnderTest, job core.Job, cause core.ReleaseCause) {
	t.Helper()
	if err := q.Release(context.Background(), job.TrackID, job.ClaimNumber, 0, cause); err != nil {
		t.Fatalf("Release %s: %v", cause, err)
	}
}

func wantFaultStreak(t *testing.T, job core.Job, want int, why string) {
	t.Helper()
	if job.FaultStreak != want {
		t.Errorf("claimed fault streak = %d, want %d: %s", job.FaultStreak, want, why)
	}
}

func claimAfterReleases(t *testing.T, q JobQueueUnderTest, causes ...core.ReleaseCause) core.Job {
	t.Helper()
	enqueued(t, q, contractIDs.NewUserId())
	job := claim(t, q)
	wantFaultStreak(t, job, 0, "a new job has had no fault")
	for _, cause := range causes {
		release(t, q, job, cause)
		job = claim(t, q)
	}
	return job
}

func contractAFaultReleaseAddsOneToTheStreakTheNextClaimReads(t *testing.T, q JobQueueUnderTest) {
	wantFaultStreak(t, claimAfterReleases(t, q, core.ReleaseAfterFault, core.ReleaseAfterFault), 2, "two faults in a row")
}

func contractACleanReleaseEndsTheStreak(t *testing.T, q JobQueueUnderTest) {
	wantFaultStreak(t, claimAfterReleases(t, q, core.ReleaseAfterFault, core.ReleaseAfterFault, core.ReleaseClean), 0, "a clean release ends the streak")
}

func contractAnUnjudgedReleaseKeepsTheStreak(t *testing.T, q JobQueueUnderTest) {
	wantFaultStreak(t, claimAfterReleases(t, q, core.ReleaseAfterFault, core.ReleaseUnjudged), 1, "a shutdown says nothing about faults")
}

func contractASettleEndsTheStreak(t *testing.T, q JobQueueUnderTest) {
	job := claimAfterReleases(t, q, core.ReleaseAfterFault)
	if err := q.Settle(context.Background(), job.TrackID, job.ClaimNumber); err != nil {
		t.Fatalf("Settle: %v", err)
	}

	wantFaultStreak(t, claim(t, q), 0, "the settled job of a track still pending starts again")
}

func contractAnEnqueueEndsTheStreak(t *testing.T, q JobQueueUnderTest) {
	job := claimAfterReleases(t, q, core.ReleaseAfterFault)
	if err := q.Release(context.Background(), job.TrackID, job.ClaimNumber, 0, core.ReleaseAfterFault); err != nil {
		t.Fatalf("Release fault: %v", err)
	}

	enqueueAcquire(t, q, job.TrackID)

	wantFaultStreak(t, claim(t, q), 0, "an enqueue is new work")
}

func contractAnEnqueueOverALiveLeaseEndsTheStreak(t *testing.T, q JobQueueUnderTest) {
	job := claimAfterReleases(t, q, core.ReleaseAfterFault)

	enqueueAcquire(t, q, job.TrackID)
	release(t, q, job, core.ReleaseUnjudged)

	wantFaultStreak(t, claim(t, q), 0, "an enqueue while the job runs is new work")
}

func contractAReclaimAfterALapsedLeaseKeepsTheStreak(t *testing.T, q JobQueueUnderTest) {
	job := claimAfterReleases(t, q, core.ReleaseAfterFault)

	q.ExpireLease(t, job.TrackID)

	wantFaultStreak(t, claim(t, q), 1, "the lost run's end is unknown")
}

func contractAStaleReleaseLeavesTheStreakAlone(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	stale := claimAfterReleases(t, q, core.ReleaseAfterFault)
	q.ExpireLease(t, stale.TrackID)
	owner := claim(t, q)

	wantLeaseLost(t, "stale Release", q.Release(ctx, stale.TrackID, stale.ClaimNumber, 0, core.ReleaseAfterFault))
	release(t, q, owner, core.ReleaseUnjudged)

	wantFaultStreak(t, claim(t, q), 1, "a release under a lost claim counts nothing")
}

func contractAReleaseForAnUnknownCauseIsRefusedAndLeavesTheStreakAlone(t *testing.T, q JobQueueUnderTest) {
	job := claimAfterReleases(t, q, core.ReleaseAfterFault)

	if err := q.Release(context.Background(), job.TrackID, job.ClaimNumber, 0, core.ReleaseCause("guess")); !errors.Is(err, core.ErrRowRefused) {
		t.Errorf("Release for an unknown cause = %v, want %v", err, core.ErrRowRefused)
	}
	q.ExpireLease(t, job.TrackID)

	wantFaultStreak(t, claim(t, q), 1, "a refused release changes nothing")
}

func contractAReleaseForAnUnknownCauseUnderALostClaimIsRefusedForItsCause(t *testing.T, q JobQueueUnderTest) {
	stale := claimAfterReleases(t, q)
	q.ExpireLease(t, stale.TrackID)
	claim(t, q)

	if err := q.Release(context.Background(), stale.TrackID, stale.ClaimNumber, 0, core.ReleaseCause("guess")); !errors.Is(err, core.ErrRowRefused) {
		t.Errorf("Release for an unknown cause under a lost claim = %v, want %v: the cause is checked before the claim", err, core.ErrRowRefused)
	}
}

func contractAnUpgradeClaimReadsTheStreak(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	q.MarkReady(t, trackID)
	if err := q.Enqueue(ctx, trackID, core.JobKindUpgrade, 0); err != nil {
		t.Fatalf("Enqueue upgrade: %v", err)
	}
	job, err := q.ClaimUpgrade(ctx, contractLease)
	if err != nil {
		t.Fatalf("ClaimUpgrade: %v", err)
	}
	release(t, q, job, core.ReleaseAfterFault)

	again, err := q.ClaimUpgrade(ctx, contractLease)
	if err != nil {
		t.Fatalf("ClaimUpgrade again: %v", err)
	}
	wantFaultStreak(t, again, 1, "an upgrade counts its faults too")
}

func pendingDepth(t *testing.T, q JobQueueUnderTest) int {
	t.Helper()
	pending, _, err := q.PendingDepth(context.Background())
	if err != nil {
		t.Fatalf("PendingDepth: %v", err)
	}
	return pending
}

func contractPendingDepthCountsOnlyTheJobsAWorkerCouldClaim(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	before := pendingDepth(t, q)
	failed, ready := enqueued(t, q, contractIDs.NewUserId()), enqueued(t, q, contractIDs.NewUserId())
	replacing := q.AddTrack(t, contractIDs.NewUserId())
	q.MarkReady(t, replacing)
	if err := q.Enqueue(ctx, replacing, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace: %v", err)
	}

	q.MarkFailed(t, failed)
	q.MarkReady(t, ready)

	if got := pendingDepth(t, q) - before; got != 1 {
		t.Errorf("PendingDepth grew by %d, want 1: only the replace can be claimed, not the acquires of a failed and a ready track", got)
	}
}

func contractAnUpgradeOfATrackThatIsNotReadyIsRefusedAndChangesNothing(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	q.MarkFailed(t, trackID)

	if err := q.Enqueue(ctx, trackID, core.JobKindUpgrade, 0); !errors.Is(err, core.ErrJobKindConflict) {
		t.Errorf("Enqueue upgrade of a failed track = %v, want ErrJobKindConflict", err)
	}

	if got := q.Status(t, trackID); got != core.TrackFailed {
		t.Errorf("status after a refused upgrade = %s, want failed", got)
	}
	if job, err := q.ClaimUpgrade(ctx, contractLease); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("ClaimUpgrade after a refused upgrade = %+v, %v, want ErrNoJobAvailable", job, err)
	}
}

func contractAnUpgradeAlreadyQueuedIsAcceptedAgainAfterItsTrackStoppedBeingReady(t *testing.T, q JobQueueUnderTest) {
	ctx := context.Background()
	trackID := q.AddTrack(t, contractIDs.NewUserId())
	q.MarkReady(t, trackID)
	if err := q.Enqueue(ctx, trackID, core.JobKindUpgrade, 0); err != nil {
		t.Fatalf("Enqueue upgrade of a ready track: %v", err)
	}
	q.MarkFailed(t, trackID)

	if err := q.Enqueue(ctx, trackID, core.JobKindUpgrade, 0); err != nil {
		t.Errorf("Enqueue upgrade again = %v, want nil: the upgrade is already queued", err)
	}

	if got := q.Status(t, trackID); got != core.TrackFailed {
		t.Errorf("status after the upgrade was asked again = %s, want failed", got)
	}
}

func contractASettledJobOfATrackStillPendingKeepsItsPlaceAheadOfLaterJobs(t *testing.T, q JobQueueUnderTest) {
	userID := contractIDs.NewUserId()
	earlier := enqueued(t, q, userID)
	owner := claim(t, q)
	later := enqueued(t, q, userID)

	if err := q.Settle(context.Background(), earlier, owner.ClaimNumber); err != nil {
		t.Fatalf("Settle: %v", err)
	}

	if next := claim(t, q); next.TrackID != earlier {
		t.Errorf("Claim after the settle = track %s, want the earlier job %s ahead of the later %s", next.TrackID, earlier, later)
	}
}

func contractABatchTheLibraryCannotRequeueQueuesNoneOfIt(t *testing.T, q JobQueueUnderTest) {
	userID := contractIDs.NewUserId()
	ready, failed := q.AddTrack(t, userID), q.AddTrack(t, userID)
	q.MarkReady(t, ready)
	q.MarkFailed(t, failed)
	q.FailRequeues(t)

	refused, err := q.EnqueueAll(context.Background(), []ids.TrackId{ready, failed}, core.JobKindReplace)

	if err == nil || len(refused) != 0 {
		t.Errorf("EnqueueAll = %v, %v, want no refusals and the library's error for the whole batch", refused, err)
	}
	if got := q.Status(t, failed); got != core.TrackFailed {
		t.Errorf("status of the failed track = %s, want failed", got)
	}
	wantNothingToClaim(t, q, "after a batch the library could not requeue")
}

func contractEveryJobOfABatchCarriesTheOneCorrelationIDMintedForIt(t *testing.T, q JobQueueUnderTest) {
	userID := contractIDs.NewUserId()
	first, second := q.AddTrack(t, userID), q.AddTrack(t, userID)
	if refused, err := q.EnqueueAll(context.Background(), []ids.TrackId{first, second}, core.JobKindAcquire); err != nil || len(refused) != 0 {
		t.Fatalf("EnqueueAll = %v, %v, want both queued", refused, err)
	}

	a, b := claim(t, q).CorrelationID, claim(t, q).CorrelationID

	if a.IsZero() || a != b {
		t.Errorf("correlation ids of the batch's two jobs = %q, %q, want one minted id on both", a, b)
	}
}

var contractCases = []struct {
	name string
	run  func(t *testing.T, q JobQueueUnderTest)
}{
	{"claim on an empty queue finds nothing", contractClaimOnAnEmptyQueueFindsNothing},
	{"an enqueued job is claimed once with its track user and kind", contractAnEnqueuedJobIsClaimedOnceWithItsTrackUserAndKind},
	{"enqueuing an unknown kind is refused", contractEnqueuingAnUnknownKindIsRefused},
	{"a job enqueued with a delay is not claimable yet", contractAJobEnqueuedWithADelayIsNotClaimableYet},
	{"a lapsed lease is reclaimed under a new claim number", contractALapsedLeaseIsReclaimedUnderANewClaim},
	{"a zombie's heartbeat release and settle fail and leave the new owner alone", contractAZombiesHeartbeatReleaseAndSettleFailAndLeaveTheNewOwnerAlone},
	{"heartbeat with the owning claim keeps the lease live", contractHeartbeatWithTheOwningClaimKeepsTheLeaseLive},
	{"heartbeat with another claim is lease lost", contractHeartbeatWithAnotherClaimIsLeaseLost},
	{"heartbeat after the lease expired is lease lost even with the owning claim", contractHeartbeatAfterTheLeaseExpiredIsLeaseLostEvenWithTheOwningClaim},
	{"heartbeat after settle is lease lost", contractHeartbeatAfterSettleIsLeaseLost},
	{"release with a delay hides the job and release without one returns it", contractReleaseWithADelayHidesTheJobAndReleaseWithoutOneReturnsIt},
	{"an enqueue over a live lease keeps the owner's lease and claim", contractAnEnqueueOverALiveLeaseKeepsTheOwnersLeaseAndClaim},
	{"settle after an enqueue over a live lease leaves the job claimable", contractSettleAfterAnEnqueueOverALiveLeaseLeavesTheJobClaimable},
	{"settle after an enqueue over a live lease of a track now ready runs nothing more", contractSettleAfterAnEnqueueOverALiveLeaseOfATrackNowReadyRunsNothingMore},
	{"settle of a job whose track is still pending leaves it claimable", contractSettleOfAJobWhoseTrackIsStillPendingLeavesItClaimable},
	{"an acquire of a failed track marks it pending and is claimed", contractAnAcquireOfAFailedTrackMarksItPendingAndIsClaimed},
	{"an acquire of a ready track is accepted and queues nothing", contractAnAcquireOfAReadyTrackIsAcceptedAndQueuesNothing},
	{"an acquire of a track no longer pending is not claimed", contractAnAcquireOfATrackNoLongerPendingIsNotClaimed},
	{"a replace of a ready track is claimed", contractAReplaceOfAReadyTrackIsClaimed},
	{"an acquire of a track no longer pending does not hold back an upgrade", contractAnAcquireOfATrackNoLongerPendingDoesNotHoldBackAnUpgrade},
	{"an enqueue of another kind over a live lease conflicts", contractAnEnqueueOfAnotherKindOverALiveLeaseConflicts},
	{"an enqueue over a lapsed lease shuts out the stale worker and keeps the new job", contractAnEnqueueOverALapsedLeaseShutsOutTheStaleWorkerAndKeepsTheNewJob},
	{"a stale settle after prior claims and a re-enqueue is lease lost", contractAStaleSettleAfterPriorClaimsAndAReenqueueIsLeaseLost},
	{"claim prefers the user with no live lease", contractClaimPrefersTheUserWithNoLiveLease},
	{"the enqueuing request's correlation id travels with every run of the job", contractTheEnqueuingRequestsCorrelationIDTravelsWithEveryRunOfTheJob},
	{"a job enqueued without a correlation id claims with a minted one", contractAJobEnqueuedWithoutACorrelationIDClaimsWithAMintedOne},
	{"an accepted second enqueue of the same kind takes the latest request's correlation id", contractAnAcceptedSecondEnqueueOfTheSameKindTakesTheLatestRequestsCorrelationID},
	{"a batch queues every track and names the ones it refuses", contractABatchQueuesEveryTrackAndNamesTheOnesItRefuses},
	{"enqueuing a deleted track says the track is missing", contractEnqueuingADeletedTrackSaysTheTrackIsMissing},
	{"a track that never existed is missing to every enqueue", contractATrackThatNeverExistedIsMissingToEveryEnqueue},
	{"deleting a claimed track loses the lease", contractDeletingAClaimedTrackLosesTheLease},
	{"a batch names the deleted track and queues the rest", contractABatchNamesTheDeletedTrackAndQueuesTheRest},
	{"deleting a track takes its queued job away", contractDeletingATrackTakesItsQueuedJobAway},
	{"a batch of nothing queues nothing", contractABatchOfNothingQueuesNothing},
	{"a refused enqueue leaves the running job's correlation id alone", contractARefusedEnqueueLeavesTheRunningJobsCorrelationIDAlone},
	{"a fault release adds one to the streak the next claim reads", contractAFaultReleaseAddsOneToTheStreakTheNextClaimReads},
	{"a clean release ends the streak", contractACleanReleaseEndsTheStreak},
	{"an unjudged release keeps the streak", contractAnUnjudgedReleaseKeepsTheStreak},
	{"a settle ends the streak", contractASettleEndsTheStreak},
	{"an enqueue ends the streak", contractAnEnqueueEndsTheStreak},
	{"an enqueue over a live lease ends the streak", contractAnEnqueueOverALiveLeaseEndsTheStreak},
	{"a reclaim after a lapsed lease keeps the streak", contractAReclaimAfterALapsedLeaseKeepsTheStreak},
	{"a stale release leaves the streak alone", contractAStaleReleaseLeavesTheStreakAlone},
	{"a release for an unknown cause is refused and leaves the streak alone", contractAReleaseForAnUnknownCauseIsRefusedAndLeavesTheStreakAlone},
	{"a release for an unknown cause under a lost claim is refused for its cause", contractAReleaseForAnUnknownCauseUnderALostClaimIsRefusedForItsCause},
	{"an upgrade claim reads the streak", contractAnUpgradeClaimReadsTheStreak},
	{"pending depth counts only the jobs a worker could claim", contractPendingDepthCountsOnlyTheJobsAWorkerCouldClaim},
	{"an upgrade of a track that is not ready is refused and changes nothing", contractAnUpgradeOfATrackThatIsNotReadyIsRefusedAndChangesNothing},
	{"an upgrade already queued is accepted again after its track stopped being ready", contractAnUpgradeAlreadyQueuedIsAcceptedAgainAfterItsTrackStoppedBeingReady},
	{"a settled job of a track still pending keeps its place ahead of later jobs", contractASettledJobOfATrackStillPendingKeepsItsPlaceAheadOfLaterJobs},
	{"a batch the library cannot requeue queues none of it", contractABatchTheLibraryCannotRequeueQueuesNoneOfIt},
	{"every job of a batch carries the one correlation id minted for it", contractEveryJobOfABatchCarriesTheOneCorrelationIDMintedForIt},
}

func JobQueueContract(t *testing.T, newQueue func(t *testing.T) JobQueueUnderTest) {
	for _, c := range contractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newQueue(t)) })
	}
}
