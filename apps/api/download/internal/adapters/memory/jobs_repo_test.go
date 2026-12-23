package memory_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/ids"
	"errors"
	"slices"
	"testing"
	"time"
)

const lease = time.Minute

func newQueue() (*memory.Queue, *clocktest.Manual) {
	c := clocktest.NewManual(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	return memory.NewQueueOfAnyTrack(nil, c.Now), c
}

func TestRunningJobs_SongsQueuedAtTheSameMomentComeInTheOrderOfTheirIds(t *testing.T) {
	c := clocktest.NewManual(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	ledger, userID := memory.NewLedger(), ids.NewUserId(ids.Real())
	queue := memory.NewQueue(nil, c.Now)
	queue.ReadStatusesFrom(ledger)
	var want []string
	for range 20 {
		id := ids.NewTrackId()
		ledger.Seed(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{ID: id, UserId: userID, Status: core.TrackPending}})
		queue.AddTrack(id)
		enqueueNow(t, queue, id)
		want = append(want, id.UUID().String())
	}
	slices.Sort(want)

	found, _, err := memory.NewRunningJobs(func() []*memory.Queue { return []*memory.Queue{queue} }).FindRunning(t.Context(), userID, 20)
	requireNoError(t, err)

	var got []string
	for _, job := range found {
		got = append(got, job.TrackID.UUID().String())
	}
	if !slices.Equal(got, want) {
		t.Errorf("FindRunning = %v, want %v", got, want)
	}
}

func enqueueNow(t *testing.T, q *memory.Queue, trackID ids.TrackId) {
	t.Helper()
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindAcquire, 0))
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("the write was refused: %v", err)
	}
}

func claim(t *testing.T, q *memory.Queue) core.Job {
	t.Helper()
	job, err := q.Claim(t.Context(), lease)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	return job
}

func claimUpgrade(t *testing.T, q *memory.Queue) core.Job {
	t.Helper()
	job, err := q.ClaimUpgrade(t.Context(), lease)
	if err != nil {
		t.Fatalf("ClaimUpgrade: %v", err)
	}
	return job
}

func wantNothingToClaim(t *testing.T, q *memory.Queue, when string) {
	t.Helper()
	if job, err := q.Claim(t.Context(), lease); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("Claim %s = %+v, %v, want ErrNoJobAvailable", when, job, err)
	}
}

func wantNoUpgradeToClaim(t *testing.T, q *memory.Queue, when string) {
	t.Helper()
	if job, err := q.ClaimUpgrade(t.Context(), lease); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("ClaimUpgrade %s = %+v, %v, want ErrNoJobAvailable", when, job, err)
	}
}

type queueDepth struct {
	pending int
	oldest  time.Duration
}

func wantDepth(t *testing.T, q *memory.Queue, want queueDepth) {
	t.Helper()
	pending, oldest, err := q.PendingDepth(t.Context())
	if got := (queueDepth{pending, oldest}); err != nil || got != want {
		t.Fatalf("PendingDepth = %+v, %v, want %+v, nil", got, err, want)
	}
}

func woken(wake <-chan struct{}) bool {
	select {
	case <-wake:
		return true
	default:
		return false
	}
}

func TestQueue_AnExpiringLeaseIsReclaimedOnlyOnceItHasLapsed(t *testing.T) {
	q, c := newQueue()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	first := claim(t, q)

	c.Advance(lease - time.Nanosecond)
	wantNothingToClaim(t, q, "a moment before the lease lapses")

	c.Advance(time.Nanosecond)
	second := claim(t, q)
	if second.TrackID != trackID || second.ClaimNumber == first.ClaimNumber || second.Run != 2 {
		t.Errorf("reclaim = %+v, want the same track at run 2 under a claim number other than %v", second, first.ClaimNumber)
	}
}

func TestQueue_AReEnqueueAfterPriorClaimsStartsANewRunAndAdvancesTheClaim(t *testing.T) {
	q, c := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	var stale core.Job
	for range 3 {
		stale = claim(t, q)
		c.Advance(2 * lease)
	}

	enqueueNow(t, q, trackID)
	job := claim(t, q)

	if job.Run != 1 || job.ClaimNumber != 5 {
		t.Errorf("Run/ClaimNumber = %d/%d, want 1/5", job.Run, job.ClaimNumber)
	}
	if err := q.Settle(ctx, trackID, stale.ClaimNumber); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("stale Settle = %v, want ErrLeaseLost", err)
	}
}

func TestQueue_AJobEnqueuedWithADelayIsClaimableOnceTheDelayHasPassed(t *testing.T) {
	q, c := newQueue()
	trackID := ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindAcquire, 10*time.Second))

	c.Advance(10*time.Second - time.Nanosecond)
	wantNothingToClaim(t, q, "a moment before the delay passed")

	c.Advance(time.Nanosecond)
	if job := claim(t, q); job.TrackID != trackID || job.Waited != 0 {
		t.Errorf("Claim = %+v, want track %s having waited 0 past its delay", job, trackID)
	}
}

func TestQueue_ReleaseWithADelayIsClaimableOnlyOnceTheClockPassesIt(t *testing.T) {
	q, c := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	job := claim(t, q)
	if err := q.Release(ctx, trackID, job.ClaimNumber, 10*time.Second, core.ReleaseUnjudged); err != nil {
		t.Fatalf("Release = %v", err)
	}

	c.Advance(9 * time.Second)
	wantNothingToClaim(t, q, "before the delay elapsed")

	c.Advance(time.Second)
	if again := claim(t, q); again.TrackID != trackID {
		t.Errorf("Claim after the delay = %+v, want track %s", again, trackID)
	}
}

func TestQueue_ReleaseOfATrackNeverEnqueuedIsALostLease(t *testing.T) {
	q, _ := newQueue()

	err := q.Release(t.Context(), ids.NewTrackId(), 1, 0, core.ReleaseUnjudged)

	if !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("Release of a track never enqueued = %v, want ErrLeaseLost", err)
	}
}

func TestQueue_ReleaseWithAStaleClaimLeavesTheOwnersLeaseLive(t *testing.T) {
	q, _ := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	owner := claim(t, q)

	if err := q.Release(ctx, trackID, owner.ClaimNumber+1, 0, core.ReleaseUnjudged); !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("Release with a stale claim = %v, want ErrLeaseLost", err)
	}

	wantNothingToClaim(t, q, "after a stale Release")
	if err := q.Heartbeat(ctx, trackID, owner.ClaimNumber, lease); err != nil {
		t.Errorf("owner Heartbeat = %v, want nil", err)
	}
}

func TestQueue_SettleRemovesTheJob(t *testing.T) {
	q, c := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	job := claim(t, q)

	if err := q.Settle(ctx, trackID, job.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v, want nil", err)
	}

	c.Advance(2 * lease)
	wantNothingToClaim(t, q, "after Settle")
	wantDepth(t, q, queueDepth{0, 0})
	if err := q.Release(ctx, trackID, job.ClaimNumber, 0, core.ReleaseUnjudged); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("Release after Settle = %v, want ErrLeaseLost", err)
	}
	if err := q.Settle(ctx, trackID, job.ClaimNumber); err != nil {
		t.Errorf("a second Settle = %v, want nil: settling a removed job is a no-op", err)
	}
}

func TestQueue_ClaimReportsHowLongTheJobWaited(t *testing.T) {
	q, c := newQueue()
	enqueueNow(t, q, ids.NewTrackId())

	c.Advance(45 * time.Second)

	if job := claim(t, q); job.Waited != 45*time.Second {
		t.Errorf("Waited = %v, want 45s", job.Waited)
	}
}

func TestQueue_ClaimTakesTheEarliestJobAmongEquallyBusyUsers(t *testing.T) {
	q, c := newQueue()
	user := ids.NewUserId(ids.Real())
	tracks := make([]ids.TrackId, 4)
	for i := range tracks {
		tracks[i] = ids.NewTrackId()
		q.RememberUser(tracks[i], user)
	}
	for _, i := range []int{2, 0, 3, 1} {
		requireNoError(t, q.Enqueue(t.Context(), tracks[i], core.JobKindAcquire, time.Duration(i)*time.Second))
	}
	c.Advance(time.Minute)

	for i, want := range tracks {
		if got := claim(t, q); got.TrackID != want {
			t.Fatalf("Claim #%d = %s, want the job available earliest, %s", i+1, got.TrackID, want)
		}
	}
}

func TestQueue_ClaimPrefersTheUserWithFewerLiveLeases(t *testing.T) {
	q, c := newQueue()
	busy, lessBusy := ids.NewUserId(ids.Real()), ids.NewUserId(ids.Real())
	add := func(user ids.UserId) ids.TrackId {
		trackID := ids.NewTrackId()
		q.RememberUser(trackID, user)
		enqueueNow(t, q, trackID)
		c.Advance(time.Second)
		return trackID
	}
	add(busy)
	add(busy)
	add(lessBusy)
	busyWaiting := add(busy)
	lessBusyWaiting := add(lessBusy)
	for range 3 {
		claim(t, q)
	}

	if got := claim(t, q); got.TrackID != lessBusyWaiting {
		t.Errorf("Claim = %s, want %s of the user with one live lease ahead of %s of the user with two", got.TrackID, lessBusyWaiting, busyWaiting)
	}
}

func TestQueue_RememberUserNamesTheOwnerOfAJobAlreadyQueued(t *testing.T) {
	q, _ := newQueue()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	user := ids.NewUserId(ids.Real())

	q.RememberUser(trackID, user)

	if job := claim(t, q); job.UserID != user {
		t.Errorf("Claim UserID = %s, want %s remembered after the enqueue", job.UserID, user)
	}
}

func TestQueue_EnqueueWakesTheWorkersWithoutBlockingOnAFullWakeChannel(t *testing.T) {
	wake := make(chan struct{}, 1)
	q := memory.NewQueueOfAnyTrack(wake, downloadtest.FixedNow)
	ctx := t.Context()
	trackID := ids.NewTrackId()

	enqueueNow(t, q, trackID)
	enqueueNow(t, q, ids.NewTrackId())
	if !woken(wake) {
		t.Fatal("no wake after Enqueue")
	}

	job := claim(t, q)
	if woken(wake) {
		t.Fatal("Claim woke the workers, want only enqueues to wake them")
	}
	if err := q.Enqueue(ctx, job.TrackID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue over the live lease: %v", err)
	}
	if !woken(wake) {
		t.Error("no wake after an Enqueue over a live lease")
	}
}

func TestQueue_AnEnqueueOverALiveLeaseRestartsTheRunCountForTheNextClaim(t *testing.T) {
	q, c := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	claim(t, q)
	c.Advance(2 * lease)
	owner := claim(t, q)

	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindAcquire, 5*time.Second))
	if err := q.Settle(ctx, trackID, owner.ClaimNumber); err != nil {
		t.Fatalf("owner Settle = %v", err)
	}

	c.Advance(5*time.Second - time.Nanosecond)
	wantNothingToClaim(t, q, "before the re-enqueue's delay passed")
	c.Advance(time.Nanosecond)
	if next := claim(t, q); next.Run != 1 {
		t.Errorf("Run after a re-enqueue over a live lease = %d, want a new run at 1", next.Run)
	}
}

func TestQueue_AReleaseClearsAReEnqueueSoTheNextSettleRemovesTheJob(t *testing.T) {
	q, c := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	enqueueNow(t, q, trackID)
	owner := claim(t, q)
	enqueueNow(t, q, trackID)

	if err := q.Release(ctx, trackID, owner.ClaimNumber, 0, core.ReleaseUnjudged); err != nil {
		t.Fatalf("Release = %v", err)
	}
	next := claim(t, q)
	if err := q.Settle(ctx, trackID, next.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v", err)
	}

	c.Advance(2 * lease)
	wantNothingToClaim(t, q, "after the Settle of the released job")
}

func TestQueue_UserAddsKeepPriorityOverUpgrades(t *testing.T) {
	q, _ := newQueue()
	ctx := t.Context()
	upgrading, added := ids.NewTrackId(), ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), upgrading, core.JobKindUpgrade, 0))
	enqueueNow(t, q, added)

	wantNoUpgradeToClaim(t, q, "while a user add waits")
	userJob := claim(t, q)
	if userJob.TrackID != added {
		t.Fatalf("Claim = %+v, want the user's add", userJob)
	}
	wantNothingToClaim(t, q, "with only an upgrade queued: an upgrade is not a user job")
	if err := q.Settle(ctx, userJob.TrackID, userJob.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v", err)
	}

	upgrade := claimUpgrade(t, q)
	if upgrade.TrackID != upgrading || upgrade.Kind != core.JobKindUpgrade {
		t.Fatalf("ClaimUpgrade = %+v, want the upgrade once no user add waits", upgrade)
	}
}

func TestQueue_ClaimUpgradeSkipsUpgradesThatAreDelayedOrLeased(t *testing.T) {
	q, c := newQueue()
	delayed, running := ids.NewTrackId(), ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), running, core.JobKindUpgrade, 0))
	claimUpgrade(t, q)
	requireNoError(t, q.Enqueue(t.Context(), delayed, core.JobKindUpgrade, time.Second))

	wantNoUpgradeToClaim(t, q, "with one upgrade leased and one delayed")

	c.Advance(time.Second)
	if got := claimUpgrade(t, q); got.TrackID != delayed {
		t.Errorf("ClaimUpgrade = %s, want the delayed %s once it is due", got.TrackID, delayed)
	}
}

func TestQueue_AUserJobThatIsNotDueYetDoesNotHoldBackUpgrades(t *testing.T) {
	q, _ := newQueue()
	upgrading := ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), ids.NewTrackId(), core.JobKindAcquire, time.Hour))
	requireNoError(t, q.Enqueue(t.Context(), upgrading, core.JobKindUpgrade, 0))

	if got := claimUpgrade(t, q); got.TrackID != upgrading {
		t.Errorf("ClaimUpgrade = %s, want %s while the only user job is delayed", got.TrackID, upgrading)
	}
}

func TestQueue_PendingDepthCountsWaitingUserJobsAndAgesTheOldestDueOne(t *testing.T) {
	q, c := newQueue()
	wantDepth(t, q, queueDepth{0, 0})

	requireNoError(t, q.Enqueue(t.Context(), ids.NewTrackId(), core.JobKindAcquire, time.Hour))
	wantDepth(t, q, queueDepth{1, 0})

	enqueueNow(t, q, ids.NewTrackId())
	c.Advance(10 * time.Second)
	enqueueNow(t, q, ids.NewTrackId())
	c.Advance(5 * time.Second)
	requireNoError(t, q.Enqueue(t.Context(), ids.NewTrackId(), core.JobKindAcquire, -20*time.Second))
	wantDepth(t, q, queueDepth{4, 20 * time.Second})

	requireNoError(t, q.Enqueue(t.Context(), ids.NewTrackId(), core.JobKindAcquire, -time.Second))
	wantDepth(t, q, queueDepth{5, 20 * time.Second})
}

func TestQueue_PendingDepthLeavesOutALiveLeaseButCountsALapsedOne(t *testing.T) {
	q, c := newQueue()
	enqueueNow(t, q, ids.NewTrackId())
	claim(t, q)
	wantDepth(t, q, queueDepth{0, 0})

	c.Advance(lease)

	wantDepth(t, q, queueDepth{1, lease})
}

func TestQueue_UpgradesAreNotCountedInTheUserQueueDepth(t *testing.T) {
	q, _ := newQueue()
	requireNoError(t, q.Enqueue(t.Context(), ids.NewTrackId(), core.JobKindUpgrade, 0))

	wantDepth(t, q, queueDepth{0, 0})
}

func TestQueue_AnUpgradeNeverOverwritesAQueuedUserJob(t *testing.T) {
	q, _ := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindReplace, 0))

	if err := q.Enqueue(ctx, trackID, core.JobKindUpgrade, 0); !errors.Is(err, core.ErrJobKindConflict) {
		t.Fatalf("Enqueue upgrade over a queued replace = %v, want ErrJobKindConflict", err)
	}

	if job := claim(t, q); job.Kind != core.JobKindReplace {
		t.Errorf("Claim = %+v, want the user's replace still queued", job)
	}
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindReplace, 0))
}

func TestQueue_AnUpgradeOverAQueuedUpgradeIsAccepted(t *testing.T) {
	q, _ := newQueue()
	trackID := ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindUpgrade, 0))

	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindUpgrade, 0))

	if got := claimUpgrade(t, q); got.TrackID != trackID {
		t.Errorf("ClaimUpgrade = %+v, want %s", got, trackID)
	}
}

func TestQueue_AnUpgradeOverARunningUpgradeKeepsTheLease(t *testing.T) {
	q, _ := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindUpgrade, 0))
	running := claimUpgrade(t, q)

	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindUpgrade, 0))

	if err := q.VerifyLease(ctx, trackID, running.ClaimNumber); err != nil {
		t.Errorf("VerifyLease after a second upgrade enqueue = %v, want the running upgrade's lease kept", err)
	}
}

func TestQueue_AUserJobTakesOverARunningUpgrade(t *testing.T) {
	q, _ := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindUpgrade, 0))
	upgrade := claimUpgrade(t, q)

	if err := q.Enqueue(ctx, trackID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace over a running upgrade = %v, want the user's job to win", err)
	}

	if err := q.Heartbeat(ctx, trackID, upgrade.ClaimNumber, lease); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("upgrade Heartbeat = %v, want ErrLeaseLost so the upgrade stops", err)
	}
	if job := claim(t, q); job.Kind != core.JobKindReplace || job.Run != 1 {
		t.Errorf("Claim = %+v, want the user's replace at run 1", job)
	}
}

func TestQueue_VerifyLeaseHoldsOnlyForTheCurrentClaimOfALiveLease(t *testing.T) {
	q, c := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	if err := q.VerifyLease(ctx, trackID, 1); !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("VerifyLease before any enqueue = %v, want ErrLeaseLost", err)
	}
	requireNoError(t, q.Enqueue(t.Context(), trackID, core.JobKindUpgrade, 0))
	if err := q.VerifyLease(ctx, trackID, 1); !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("VerifyLease before the claim = %v, want ErrLeaseLost", err)
	}
	job := claimUpgrade(t, q)

	if err := q.VerifyLease(ctx, trackID, job.ClaimNumber); err != nil {
		t.Fatalf("VerifyLease on the current claim = %v, want nil", err)
	}
	if err := q.VerifyLease(ctx, trackID, job.ClaimNumber+1); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("VerifyLease on another claim = %v, want ErrLeaseLost", err)
	}

	c.Advance(lease)
	if err := q.VerifyLease(ctx, trackID, job.ClaimNumber); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("VerifyLease once the lease lapsed = %v, want ErrLeaseLost", err)
	}
}

func TestQueue_HeartbeatExtendsTheLeaseFromNow(t *testing.T) {
	q, c := newQueue()
	ctx := t.Context()
	trackID := ids.NewTrackId()
	if err := q.Heartbeat(ctx, trackID, 1, lease); !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("Heartbeat of a track never enqueued = %v, want ErrLeaseLost", err)
	}
	enqueueNow(t, q, trackID)
	if err := q.Heartbeat(ctx, trackID, 0, lease); !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("Heartbeat of a job not yet claimed = %v, want ErrLeaseLost", err)
	}
	job := claim(t, q)

	c.Advance(30 * time.Second)
	if err := q.Heartbeat(ctx, trackID, job.ClaimNumber, lease); err != nil {
		t.Fatalf("Heartbeat = %v", err)
	}

	c.Advance(lease - time.Nanosecond)
	wantNothingToClaim(t, q, "a moment before the extended lease lapses")
	c.Advance(time.Nanosecond)
	claim(t, q)
}

type tickingClock struct{ now time.Time }

func (c *tickingClock) Now() time.Time {
	c.now = c.now.Add(time.Millisecond)
	return c.now
}

type contractQueue struct {
	*memory.Queue
	clock  *tickingClock
	ledger *memory.Ledger
}

func (q contractQueue) AddTrack(_ *testing.T, userID ids.UserId) ids.TrackId {
	trackID := ids.NewTrackId()
	q.ledger.Seed(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{ID: trackID, UserId: userID, Status: core.TrackPending}})
	q.Queue.AddTrack(trackID)
	q.RememberUser(trackID, userID)
	return trackID
}

func (q contractQueue) MarkReady(_ *testing.T, trackID ids.TrackId) {
	track, _ := q.ledger.Track(trackID)
	track.Status = core.TrackReady
	q.ledger.Seed(track)
}

func (q contractQueue) MarkFailed(_ *testing.T, trackID ids.TrackId) {
	track, _ := q.ledger.Track(trackID)
	track.Status, track.FailureReason = core.TrackFailed, "download_failed"
	q.ledger.Seed(track)
}

func (q contractQueue) FailRequeues(*testing.T) {
	q.ledger.FailWrites(errors.New("the library is down"))
}

func (q contractQueue) Status(_ *testing.T, trackID ids.TrackId) core.TrackStatus {
	track, _ := q.ledger.Track(trackID)
	return track.Status
}

func (q contractQueue) DeleteTrack(_ *testing.T, trackID ids.TrackId) { q.ledger.DeleteTrack(trackID) }

func (q contractQueue) ExpireLease(*testing.T, ids.TrackId) {
	q.clock.now = q.clock.now.Add(2 * time.Hour)
}

type contractUnqueued struct {
	*memory.Queue
	*memory.UnqueuedTracks
	clock *tickingClock
}

func (u contractUnqueued) Now() time.Time { return u.clock.now }

func (u contractUnqueued) AddPendingWithoutJob(_ *testing.T, userID ids.UserId, age time.Duration) ids.TrackId {
	trackID := ids.NewTrackId()
	u.AddPending(trackID, userID, u.clock.now.Add(-age))
	return trackID
}

func (u contractUnqueued) AddFailedWithoutJob(_ *testing.T, userID ids.UserId, age time.Duration) ids.TrackId {
	trackID := ids.NewTrackId()
	u.AddFailed(trackID, userID, u.clock.now.Add(-age))
	return trackID
}

func TestUnqueuedTracks_KeepsTheUnqueuedTracksContract(t *testing.T) {
	contracttest.UnqueuedTracksContract(t, func(*testing.T) contracttest.UnqueuedTracksUnderTest {
		c := &tickingClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
		queue := memory.NewQueue(nil, c.Now)
		return contractUnqueued{Queue: queue, UnqueuedTracks: memory.NewUnqueuedTracks(queue), clock: c}
	})
}

func TestQueue_KeepsTheDownloadQueueContract(t *testing.T) {
	contracttest.JobQueueContract(t, func(*testing.T) contracttest.JobQueueUnderTest {
		c := &tickingClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
		ledger := memory.NewLedger()
		queue := memory.NewQueue(nil, c.Now)
		queue.ReadStatusesFrom(ledger)
		return contractQueue{Queue: queue, clock: c, ledger: ledger}
	})
}
