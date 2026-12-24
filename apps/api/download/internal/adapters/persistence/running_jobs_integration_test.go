package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"
	"time"
)

type attemptRig struct {
	contractPgxJobQueue
	running *persistence.PostgresRunningJobs
	track   ids.TrackId
}

func newAttemptRig(t *testing.T) attemptRig {
	t.Helper()
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	requeuer := &contractRequeuer{tracksRequeuer: tracksRequeuer{pool: pool}}
	return attemptRig{
		contractPgxJobQueue: contractPgxJobQueue{PostgresJobQueue: persistence.MustNewPostgresJobQueue(pool, requeuer), pool: pool, requeuing: requeuer},
		running:             persistence.NewPostgresRunningJobs(pool),
		track:               insertFailedTrackForUser(t, pool, ids.NewUserId(ids.Real())),
	}
}

func (r attemptRig) want(t *testing.T, when string, want core.Attempt) {
	t.Helper()
	got, err := r.running.AttemptOf(t.Context(), r.track)
	if err != nil || got != want {
		t.Errorf("AttemptOf %s = %+v, %v, want %+v", when, got, err, want)
	}
}

func (r attemptRig) enqueue(t *testing.T, kind core.JobKind) {
	t.Helper()
	if err := r.Enqueue(t.Context(), r.track, kind, 0); err != nil {
		t.Fatalf("Enqueue %s: %v", kind, err)
	}
}

func (r attemptRig) claim(t *testing.T) core.ClaimNumber {
	t.Helper()
	job, err := r.Claim(t.Context(), time.Minute)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	return job.ClaimNumber
}

func (r attemptRig) settle(t *testing.T, claim core.ClaimNumber) {
	t.Helper()
	if err := r.Settle(t.Context(), r.track, claim); err != nil {
		t.Fatalf("Settle: %v", err)
	}
}

func TestPostgresRunningJobs_AFirstRunAndARetryAreEachANewAttemptThatRunsUntilItEnds(t *testing.T) {
	r := newAttemptRig(t)
	r.want(t, "before any run", core.Attempt{Number: 0, IsRunning: false})

	r.enqueue(t, core.JobKindAcquire)
	r.want(t, "of a queued song", core.Attempt{Number: 1, IsRunning: true})
	first := r.claim(t)
	r.want(t, "of a running song", core.Attempt{Number: 1, IsRunning: true})
	r.MarkFailed(t, r.track)
	r.settle(t, first)
	r.want(t, "after the failure", core.Attempt{Number: 1, IsRunning: false})

	r.enqueue(t, core.JobKindAcquire)
	r.want(t, "of a queued retry", core.Attempt{Number: 2, IsRunning: true})
}

func TestPostgresRunningJobs_AReplaceOfAReadySongIsANewAttemptThatRunsUntilItIsSettled(t *testing.T) {
	r := newAttemptRig(t)
	r.MarkReady(t, r.track)

	r.enqueue(t, core.JobKindReplace)
	r.want(t, "of a queued replace", core.Attempt{Number: 1, IsRunning: true})
	replace := r.claim(t)
	r.want(t, "of a running replace", core.Attempt{Number: 1, IsRunning: true})
	r.settle(t, replace)
	r.want(t, "after the replace", core.Attempt{Number: 1, IsRunning: false})
}

func TestPostgresRunningJobs_AQuietUpgradeIsCountedAndNeverShownAsRunning(t *testing.T) {
	r := newAttemptRig(t)
	r.MarkReady(t, r.track)

	r.enqueue(t, core.JobKindUpgrade)
	r.want(t, "of a queued upgrade", core.Attempt{Number: 0, IsRunning: false})
	if _, err := r.ClaimUpgrade(t.Context(), time.Minute); err != nil {
		t.Fatalf("ClaimUpgrade: %v", err)
	}
	r.want(t, "of a running upgrade", core.Attempt{Number: 1, IsRunning: false})

	r.enqueue(t, core.JobKindReplace)
	queued, err := r.running.AttemptOf(t.Context(), r.track)
	if claimed := r.claim(t); err != nil || queued != (core.Attempt{Number: int(claimed), IsRunning: true}) {
		t.Errorf("AttemptOf a replace queued over an upgrade = %+v, %v, want the number %d its run gets", queued, err, claimed)
	}
}

func TestPostgresRunningJobs_AJobThatWaitsForItsNextTryIsAlreadyTheNextAttempt(t *testing.T) {
	r := newAttemptRig(t)
	r.enqueue(t, core.JobKindAcquire)
	if err := r.Release(t.Context(), r.track, r.claim(t), 0, core.ReleaseClean); err != nil {
		t.Fatalf("Release: %v", err)
	}

	r.want(t, "between two tries", core.Attempt{Number: 2, IsRunning: true})

	r.claim(t)
	r.want(t, "of the second try", core.Attempt{Number: 2, IsRunning: true})
}

func TestPostgresRunningJobs_ARunWhoseLeaseRanOutKeepsItsAttemptBecauseItCanStillEnd(t *testing.T) {
	r := newAttemptRig(t)
	r.enqueue(t, core.JobKindAcquire)
	r.claim(t)

	r.ExpireLease(t, r.track)

	r.want(t, "after the lease ran out", core.Attempt{Number: 1, IsRunning: true})
}

func TestPostgresRunningJobs_ATrackWithoutAJobHasNoAttempt(t *testing.T) {
	r := newAttemptRig(t)
	r.track = ids.NewTrackId()

	r.want(t, "of a track with no job", core.Attempt{})
}
