package service_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service"
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
)

type everyFetchFails struct{ calls atomic.Int32 }

func (f *everyFetchFails) Fetch(context.Context, domain.AudioCandidate, string) (domain.FetchedAudio, error) {
	f.calls.Add(1)
	return domain.FetchedAudio{}, errors.New("fetch boom")
}

func failingRanked(count int) []domain.AudioCandidate {
	ranked := make([]domain.AudioCandidate, count)
	for i := range ranked {
		ranked[i] = downloadtest.Candidate(fmt.Sprintf("https://example.com/%d", i))
	}
	return ranked
}

func TestDownloadStep_StartsNoMoreDownloadsThanTheAttemptBudgetAcrossWindows(t *testing.T) {
	fetcher := &everyFetchFails{}
	ac := &service.AcquisitionContext{Ranked: failingRanked(service.MaxDownloadAttempts + 3)}

	_, err := newTestDownloadStep(fetcher, withTestVerifyWidth(3)).Execute(t.Context(), ac, service.AfterSelect{})

	if err == nil {
		t.Fatal("Execute = nil with every fetch failing, want an error")
	}
	if got := int(fetcher.calls.Load()); got != service.MaxDownloadAttempts {
		t.Errorf("fetched %d candidates, want the budget of %d", got, service.MaxDownloadAttempts)
	}
}

func TestDownloadStep_NumbersEachWindowFromZeroAndTrimsTheLastToTheBudget(t *testing.T) {
	ac := &service.AcquisitionContext{Ranked: failingRanked(service.MaxDownloadAttempts + 3)}

	if _, err := newTestDownloadStep(&everyFetchFails{}, withTestVerifyWidth(3)).Execute(t.Context(), ac, service.AfterSelect{}); err == nil {
		t.Fatal("Execute = nil with every fetch failing, want an error")
	}

	perWindow := map[int]int{}
	for _, attempted := range ac.Attempted {
		perWindow[attempted.Window]++
	}
	want := map[int]int{0: 3, 1: 3, 2: service.MaxDownloadAttempts - 6}
	if fmt.Sprint(perWindow) != fmt.Sprint(want) {
		t.Errorf("attempts per window = %v, want %v", perWindow, want)
	}
}
