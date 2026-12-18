package downloadtest_test

import (
	"altune/api/download/downloadtest"
	"context"
	"errors"
	"testing"
)

var errSourceDown = errors.New("source down")

type stubFinder struct {
	found []downloadtest.AudioCandidate
	err   error
}

func (f stubFinder) Find(context.Context, downloadtest.FindRequest) ([]downloadtest.AudioCandidate, error) {
	return f.found, f.err
}

func TestPlainFinder_HandsOnWhatTheFinderFound(t *testing.T) {
	found := []downloadtest.AudioCandidate{downloadtest.Candidate("https://a.invalid/1"), downloadtest.Candidate("https://a.invalid/2")}

	got, err := downloadtest.PlainFinder(stubFinder{found: found}).FindReportingOutage(t.Context(), downloadtest.FindRequest{Title: "Song"})

	if err != nil || len(got.Candidates) != 2 || got.Candidates[1].URL != found[1].URL {
		t.Errorf("FindReportingOutage = %+v, %v, want both candidates in order and no error", got, err)
	}
}

func TestPlainFinder_KeepsTheFindersErrorAndWhatItFoundBeforeIt(t *testing.T) {
	found := []downloadtest.AudioCandidate{downloadtest.Candidate("https://a.invalid/1")}

	got, err := downloadtest.PlainFinder(stubFinder{found: found, err: errSourceDown}).FindReportingOutage(t.Context(), downloadtest.FindRequest{})

	if !errors.Is(err, errSourceDown) || len(got.Candidates) != 1 {
		t.Errorf("FindReportingOutage = %+v, %v, want the one candidate and an error that is errSourceDown", got, err)
	}
}

type stubFetcher struct {
	fetched downloadtest.FetchedAudio
	err     error
}

func (f stubFetcher) Fetch(context.Context, downloadtest.AudioCandidate, string) (downloadtest.FetchedAudio, error) {
	return f.fetched, f.err
}

func TestPlainFetcher_HandsOnTheFetchedFileOrTheFetchersError(t *testing.T) {
	fetched := downloadtest.FetchedAudio{Path: "/tmp/fixture.mp3"}
	got, err := downloadtest.PlainFetcher(stubFetcher{fetched: fetched}).Fetch(t.Context(), downloadtest.Candidate("https://a.invalid/1"), t.TempDir())
	if err != nil || got.Path != fetched.Path {
		t.Errorf("Fetch = %+v, %v, want %s and no error", got, err, fetched.Path)
	}

	if _, err := downloadtest.PlainFetcher(stubFetcher{err: errSourceDown}).Fetch(t.Context(), downloadtest.Candidate("https://a.invalid/1"), t.TempDir()); !errors.Is(err, errSourceDown) {
		t.Errorf("Fetch error = %v, want one that is errSourceDown", err)
	}
}

func TestPlainFetcher_OffersNoPreviewSoTheUpgradeCheckSkipsIt(t *testing.T) {
	preview, ok := downloadtest.PlainFetcher(stubFetcher{}).PreviewFetcherFor(downloadtest.Candidate("https://a.invalid/1"))

	if ok || preview != nil {
		t.Errorf("PreviewFetcherFor = %v, %v, want none", preview, ok)
	}
}
