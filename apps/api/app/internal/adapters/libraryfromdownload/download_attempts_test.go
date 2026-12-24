package libraryfromdownload_test

import (
	"altune/api/app/internal/adapters/libraryfromdownload"
	"altune/api/download"
	"altune/api/library"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
)

type knownAttempts struct {
	of  map[ids.TrackId]download.Attempt
	err error
}

func (a knownAttempts) AttemptOf(_ context.Context, trackID ids.TrackId) (download.Attempt, error) {
	return a.of[trackID], a.err
}

func TestDownloadAttempts_LibraryGetsTheAttemptOfTheTrackItAsksAbout(t *testing.T) {
	track, other := ids.NewTrackId(), ids.NewTrackId()
	known := knownAttempts{of: map[ids.TrackId]download.Attempt{track: {Number: 4, IsRunning: true}, other: {Number: 9}}}

	got, err := libraryfromdownload.NewDownloadAttempts(known).AttemptOf(t.Context(), track)

	if want := (library.DownloadAttempt{Number: 4, IsRunning: true}); err != nil || got != want {
		t.Errorf("AttemptOf = %+v, %v, want %+v", got, err, want)
	}
}

func TestDownloadAttempts_AnOutageKeepsItsCause(t *testing.T) {
	outage := errors.New("database unavailable")

	_, err := libraryfromdownload.NewDownloadAttempts(knownAttempts{err: outage}).AttemptOf(t.Context(), ids.NewTrackId())

	if !errors.Is(err, outage) {
		t.Errorf("AttemptOf = %v, want the outage", err)
	}
}
