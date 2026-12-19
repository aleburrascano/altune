package core_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"errors"
	"testing"
)

func TestClaimNumber_OnlyTheCurrentClaimOrADeclaredNoClaimMayWrite(t *testing.T) {
	var forgotten core.ClaimNumber
	cases := []struct {
		name          string
		held, current core.ClaimNumber
		want          error
	}{
		{"the current claim", 3, 3, nil},
		{"a job no one has claimed yet", 3, 0, nil},
		{"an older claim", 2, 3, core.ErrLeaseLost},
		{"a newer claim", 4, 3, core.ErrLeaseLost},
		{"declared to hold no claim", core.NoClaim, 3, nil},
		{"forgotten", forgotten, 3, core.ErrClaimNumberMissing},
		{"forgotten on a job no one has claimed yet", forgotten, 0, core.ErrClaimNumberMissing},
		{"below every real number", -2, 3, core.ErrClaimNumberMissing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.held.CheckAgainst(tc.current); !errors.Is(err, tc.want) {
				t.Errorf("CheckAgainst = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestJob_OnlyAJobOutsideTheSchedulerMayRunWithoutAClaim(t *testing.T) {
	user, track := ids.NewUserId(ids.Real()), ids.NewTrackId()
	cases := []struct {
		name string
		job  core.AcquisitionJob
		want core.ClaimNumber
	}{
		{"run outside the scheduler", core.AcquisitionJob{}, core.NoClaim},
		{"run outside the scheduler under a claim", core.AcquisitionJob{Claim: 2}, 2},
		{"run by the scheduler", core.AcquisitionJob{SchedulerOwned: true, Claim: 5}, 5},
		{"run by the scheduler with its number forgotten", core.AcquisitionJob{SchedulerOwned: true}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.job.UserID, tc.job.TrackID = user, track

			if got, want := tc.job.TrackClaim(), (core.TrackClaim{TrackID: track, UserID: user, Number: tc.want}); got != want {
				t.Errorf("TrackClaim = %+v, want %+v", got, want)
			}
		})
	}
}
