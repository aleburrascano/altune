package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/download/internal/shell/pipeline"
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
)

type everyFetchFails struct{ calls atomic.Int32 }

func (f *everyFetchFails) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	f.calls.Add(1)
	return core.FetchedAudio{}, errors.New("fetch boom")
}

func failingRanked(count int) []core.AudioCandidate {
	ranked := make([]core.AudioCandidate, count)
	for i := range ranked {
		ranked[i] = downloadtest.Candidate(fmt.Sprintf("https://example.com/%d", i))
	}
	return ranked
}

func TestDownloadStep_StartsNoMoreDownloadsThanTheAttemptBudgetAcrossWindows(t *testing.T) {
	fetcher := &everyFetchFails{}
	ac := &pipeline.AcquisitionContext{Ranked: failingRanked(attempts.MaxDownloads + 3)}

	_, err := newTestDownloadStep(fetcher, withTestVerifyWidth(3)).Execute(t.Context(), ac, pipeline.AfterSelect{})

	if err == nil {
		t.Fatal("Execute = nil with every fetch failing, want an error")
	}
	if got := int(fetcher.calls.Load()); got != attempts.MaxDownloads {
		t.Errorf("fetched %d candidates, want the budget of %d", got, attempts.MaxDownloads)
	}
}

func TestDownloadStep_NumbersEachWindowFromZeroAndTrimsTheLastToTheBudget(t *testing.T) {
	ac := &pipeline.AcquisitionContext{Ranked: failingRanked(attempts.MaxDownloads + 3)}

	if _, err := newTestDownloadStep(&everyFetchFails{}, withTestVerifyWidth(3)).Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("Execute = nil with every fetch failing, want an error")
	}

	perWindow := map[int]int{}
	for _, attempted := range ac.Attempted {
		perWindow[attempted.Window]++
	}
	want := map[int]int{0: 3, 1: 3, 2: attempts.MaxDownloads - 6}
	if fmt.Sprint(perWindow) != fmt.Sprint(want) {
		t.Errorf("attempts per window = %v, want %v", perWindow, want)
	}
}
