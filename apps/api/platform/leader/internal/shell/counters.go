package shell

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/shared/telemetry"
)

type electionCounters struct {
	attempts  *telemetry.Counter
	wins      *telemetry.Counter
	contended *telemetry.Counter
	failures  *telemetry.Counter
	termEnds  *telemetry.Counter
	holdsLost *telemetry.Counter
}

func newElectionCounters(metrics *telemetry.Registry) electionCounters {
	return electionCounters{
		attempts:  metrics.Counter("leader_attempts_total"),
		wins:      metrics.Counter("leader_wins_total"),
		contended: metrics.Counter("leader_contended_total"),
		failures:  metrics.Counter("leader_failures_total"),
		termEnds:  metrics.Counter("leader_term_ends_total"),
		holdsLost: metrics.Counter("leader_holds_lost_total"),
	}
}

func (c electionCounters) read() core.Counters {
	return core.Counters{
		Attempts:  c.attempts.Value(),
		Wins:      c.wins.Value(),
		Contended: c.contended.Value(),
		Failures:  c.failures.Value(),
		TermEnds:  c.termEnds.Value(),
		HoldsLost: c.holdsLost.Value(),
	}
}
