package core_test

import (
	"altune/api/download/internal/core"
	"context"
	"errors"
	"math"
	"testing"
)

func runningContext(t *testing.T) context.Context { return t.Context() }

func cancelledContext(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func expiredContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 0)
	t.Cleanup(cancel)
	return ctx
}

func TestJob_AJobWithoutAReporterReportsToNobody(t *testing.T) {
	var job core.AcquisitionJob

	job.Progress().Meta("title", "artist", "album")
	job.Progress().Stage(t.Context(), "search")
}

func TestJob_VerifyCommitAsksTheCheckItCarries(t *testing.T) {
	refused := errors.New("lease lost")
	cases := []struct {
		name string
		job  core.AcquisitionJob
		want error
	}{
		{"no check admits the commit", core.AcquisitionJob{}, nil},
		{"a refusing check refuses it", core.AcquisitionJob{CommitCheck: func(context.Context) error { return refused }}, refused},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.job.VerifyCommit(t.Context()); !errors.Is(got, tc.want) {
				t.Errorf("VerifyCommit = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestJob_OnlyASchedulerOwnedJobTreatsItsContextEndingAsTheSchedulersDoing(t *testing.T) {
	cases := []struct {
		name          string
		job           core.AcquisitionJob
		ctx           func(*testing.T) context.Context
		wantCancelled bool
		wantHandedOff bool
	}{
		{"owned and cancelled", core.AcquisitionJob{SchedulerOwned: true}, cancelledContext, true, true},
		{"owned and past its deadline", core.AcquisitionJob{SchedulerOwned: true}, expiredContext, true, false},
		{"owned and still running", core.AcquisitionJob{SchedulerOwned: true}, runningContext, false, false},
		{"not owned and cancelled", core.AcquisitionJob{}, cancelledContext, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tc.ctx(t)
			if got := tc.job.CancelledByScheduler(ctx); got != tc.wantCancelled {
				t.Errorf("CancelledByScheduler = %v, want %v", got, tc.wantCancelled)
			}
			if got := tc.job.HandedOverByScheduler(ctx); got != tc.wantHandedOff {
				t.Errorf("HandedOverByScheduler = %v, want %v", got, tc.wantHandedOff)
			}
		})
	}
}

func TestAcquisitionEvidence_IsStorableOnlyWithAFiniteScoreAndLengthGap(t *testing.T) {
	gap := func(seconds float64) *float64 { return &seconds }
	cases := []struct {
		name     string
		evidence core.AcquisitionEvidence
		want     bool
	}{
		{"a score and a gap", core.AcquisitionEvidence{FingerprintScore: 0.9, DurationDeltaSeconds: gap(-1.5)}, true},
		{"no gap measured", core.AcquisitionEvidence{FingerprintScore: 0.9}, true},
		{"a score that is not a number", core.AcquisitionEvidence{FingerprintScore: math.NaN()}, false},
		{"an infinite score", core.AcquisitionEvidence{FingerprintScore: math.Inf(1)}, false},
		{"a gap that is not a number", core.AcquisitionEvidence{DurationDeltaSeconds: gap(math.NaN())}, false},
		{"an infinite gap", core.AcquisitionEvidence{DurationDeltaSeconds: gap(math.Inf(-1))}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.evidence.Storable(); got != tc.want {
				t.Errorf("Storable() = %v, want %v", got, tc.want)
			}
		})
	}
}
