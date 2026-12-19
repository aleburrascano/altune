package core_test

import (
	"altune/api/download/internal/core"
	"errors"
	"testing"
)

func TestCollectCandidates_NothingFoundWhileASourceWasDownIsAnOutageNotABrokenSearch(t *testing.T) {
	broken := errors.New("unreadable answer")
	down := &core.SourceUnavailableError{Source: "youtube", Err: errors.New("bot check")}
	answers := []error{broken, down, nil}

	found, outage, err := core.CollectCandidatesReportingOutage(core.CandidateSearches{
		Count:     len(answers),
		Run:       func(i int) ([]core.AudioCandidate, error) { return nil, answers[i] },
		OnSuccess: func(int, []core.AudioCandidate) {},
		OnError:   func(int, error) {},
		AllFailed: func(first error) error { return first },
	})

	if len(found) != 0 || !errors.Is(outage, down) || !errors.Is(err, down) || errors.Is(err, core.ErrSearchDegraded) {
		t.Errorf("found %v, outage %v, err %v, want the outage as both: it is retried, a broken search is not", found, outage, err)
	}
}
