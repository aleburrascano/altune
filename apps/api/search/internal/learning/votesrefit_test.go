package learning_test

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"errors"
	"strings"
	"testing"
	"time"
)

var refitBase = time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)

func timedRecords(t *testing.T, queries int) []capture.Record {
	t.Helper()
	records, err := capture.ReadRecords(strings.NewReader(votesCapture(t, queries)))
	if err != nil {
		t.Fatal(err)
	}
	for i := range records {
		records[i].TappedAt = refitBase.Add(time.Duration(i) * time.Hour)
	}
	return records
}

func refitLive(t *testing.T, cutoff time.Time) learning.VotesLive {
	t.Helper()
	live := fittedLive(t, request(t, 10))
	live.Document.TrainedThrough = cutoff
	return live
}

func refitOptions() learning.VotesOptions {
	opt := learning.DefaultVotesOptions()
	opt.Lambdas = []float64{0.001, 0.1}
	opt.Drops = []float64{0, 0.3}
	return opt
}

func TestRefitVotes_WithNoTapNewerThanTheLiveCutoffThereIsNothingToDo(t *testing.T) {
	records := timedRecords(t, 12)
	live := refitLive(t, records[len(records)-1].TappedAt)

	_, err := learning.RefitVotes(records, nil, live, domain.RecordingIndex{}, refitOptions(), "hash")

	if !errors.Is(err, learning.ErrNoNewTaps) {
		t.Fatalf("err = %v, want ErrNoNewTaps", err)
	}
}

func TestRefitVotes_WithNoTapAtOrBeforeTheLiveCutoffThereIsNoComparisonModel(t *testing.T) {
	records := timedRecords(t, 12)
	live := refitLive(t, refitBase.Add(-time.Hour))

	_, err := learning.RefitVotes(records, nil, live, domain.RecordingIndex{}, refitOptions(), "hash")

	if !errors.Is(err, learning.ErrNoSeenTaps) {
		t.Fatalf("err = %v, want ErrNoSeenTaps", err)
	}
}

func TestRefitVotes_ScoresOnTheNewTapsAndPublishesAModelRefitOnAllOfThem(t *testing.T) {
	records := timedRecords(t, 30)
	cutoff := records[19].TappedAt
	live := refitLive(t, cutoff)

	out, err := learning.RefitVotes(records, nil, live, domain.RecordingIndex{}, refitOptions(), "the-hash")
	if err != nil {
		t.Fatalf("RefitVotes: %v", err)
	}

	if !out.Gate.Adopt || out.Gate.Window != 10 {
		t.Fatalf("gate = %+v, want adopted on the 10 taps newer than the cutoff", out.Gate)
	}
	if !out.Document.TrainedThrough.Equal(records[29].TappedAt) {
		t.Errorf("trained through %v, want the newest tap %v", out.Document.TrainedThrough, records[29].TappedAt)
	}
	if out.Document.TrainingDataHash != "the-hash" || out.Document.HeldOut.Taps != 30 {
		t.Errorf("document hash %q and %d held-out taps, want the refit on all 30 taps", out.Document.TrainingDataHash, out.Document.HeldOut.Taps)
	}
}
