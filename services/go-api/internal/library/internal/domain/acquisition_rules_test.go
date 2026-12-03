package domain_test

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"testing"
	"time"
)

func TestTrackMethodsAgreeWithTransition(t *testing.T) {
	t.Parallel()

	now := clock.Func(func() time.Time { return time.Unix(1_700_000_000, 0) })
	for _, from := range domain.AcquisitionStatuses() {
		for _, event := range domain.AcquisitionEvents() {
			track := trackIn(t, from)
			_, wantErr := domain.Transition(from, event)

			var err error
			switch event {
			case domain.EventMarkReady:
				err = track.MarkReady("audio/a.mp3", ids.Real)
			case domain.EventReplaceAudio:
				err = track.ReplaceAudio("audio/b.mp3", ids.Real)
			case domain.EventMarkFailed:
				err = track.MarkFailed("no match")
			case domain.EventFailPending:
				err = track.FailAcquisition("no match")
			case domain.EventRevertToPending:
				err = track.RevertToPending(now)
			}

			if (err == nil) != (wantErr == nil) {
				t.Errorf("%s from %s: track err=%v, Transition err=%v", event, from, err, wantErr)
			}
		}
	}
}

func trackIn(t *testing.T, status domain.DownloadStatus) *domain.Track {
	t.Helper()
	track, err := domain.NewTrack(domain.NewTrackInput{
		UserId: ids.NewUserId(ids.Real()), Title: "Song", Artist: "Artist",
	}, func() time.Time { return time.Unix(1_700_000_000, 0) }, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	switch status {
	case domain.AcquisitionPending:
	case domain.AcquisitionReady:
		if err := track.MarkReady("audio/a.mp3", ids.Real); err != nil {
			t.Fatalf("MarkReady: %v", err)
		}
	case domain.AcquisitionFailed:
		if err := track.MarkFailed("first failure"); err != nil {
			t.Fatalf("MarkFailed: %v", err)
		}
	}
	return track
}
