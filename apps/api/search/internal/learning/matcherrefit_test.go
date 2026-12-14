package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"errors"
	"testing"
	"time"
)

func matcherRefitInputs(t *testing.T, cutoff time.Time) (learning.MatcherLive, learning.MatcherOptions) {
	t.Helper()
	doc, err := search.EmbeddedMatcherDocument()
	if err != nil {
		t.Fatal(err)
	}
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		t.Fatal(err)
	}
	votes, err := search.EmbeddedVotes()
	if err != nil {
		t.Fatal(err)
	}
	doc.TrainedThrough = cutoff
	opt := learning.DefaultMatcherOptions()
	opt.Votes = votes
	return learning.MatcherLive{Document: doc, Matcher: matcher}, opt
}

func TestRefitMatcher_WithNoTapNewerThanTheLiveCutoffThereIsNothingToDo(t *testing.T) {
	records := timedRecords(t, 12)
	live, opt := matcherRefitInputs(t, records[len(records)-1].TappedAt)

	_, err := learning.RefitMatcher(records, nil, live, domain.RecordingIndex{}, opt, "hash")

	if !errors.Is(err, learning.ErrNoNewTaps) {
		t.Fatalf("err = %v, want ErrNoNewTaps", err)
	}
}

func TestRefitMatcher_WithNoTapAtOrBeforeTheLiveCutoffThereIsNoComparisonModel(t *testing.T) {
	records := timedRecords(t, 12)
	live, opt := matcherRefitInputs(t, refitBase.Add(-time.Hour))

	_, err := learning.RefitMatcher(records, nil, live, domain.RecordingIndex{}, opt, "hash")

	if !errors.Is(err, learning.ErrNoSeenTaps) {
		t.Fatalf("err = %v, want ErrNoSeenTaps", err)
	}
}

func TestRefitMatcher_TapsThatHoldNoLabeledPairLeaveTheLiveModelAlone(t *testing.T) {
	records := timedRecords(t, 30)
	live, opt := matcherRefitInputs(t, records[19].TappedAt)

	_, err := learning.RefitMatcher(records, nil, live, domain.RecordingIndex{}, opt, "hash")

	if !errors.Is(err, learning.ErrNoPositives) {
		t.Fatalf("err = %v, want ErrNoPositives: taps without an ISRC or UPC teach no same-item pair", err)
	}
}
