package monitoringfromleader_test

import (
	"altune/api/app/internal/adapters/monitoringfromleader"
	"altune/api/platform/leader"
	"altune/api/platform/monitoring"
	"testing"
)

func TestLeaderCounters_CarriesEveryCounter(t *testing.T) {
	source := func() leader.Counters {
		return leader.Counters{Attempts: 4, Wins: 3, Contended: 1, Failures: 7, TermEnds: 2, HoldsLost: 5}
	}

	got := monitoringfromleader.NewLeaderCounters(source).LeaderCounters()

	want := monitoring.LeaderCounters{Attempts: 4, Wins: 3, Contended: 1, Failures: 7, TermEnds: 2, HoldsLost: 5}
	if got != want {
		t.Errorf("counters = %+v, want %+v", got, want)
	}
}
