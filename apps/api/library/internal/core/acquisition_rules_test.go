package core_test

import (
	"altune/api/library/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"testing"
	"time"
)

func TestTrackMethodsAgreeWithTransition(t *testing.T) {
	t.Parallel()

	now := clock.Func(func() time.Time { return time.Unix(1_700_000_000, 0) })
	for _, from := range core.AcquisitionStatuses() {
		for _, event := range core.AcquisitionEvents() {
			track := trackIn(t, from)
			_, wantErr := core.Transition(from, event)

			var err error
			switch event {
			case core.EventMarkReady:
				err = track.MarkReady("audio/a.mp3", ids.Real)
			case core.EventReplaceAudio:
				err = track.ReplaceAudio("audio/b.mp3", ids.Real)
			case core.EventMarkFailed:
				err = track.MarkFailed("no match")
			case core.EventFailPending:
				err = track.FailAcquisition("no match")
			case core.EventRevertToPending:
				err = track.RevertToPending(now)
			}

			if (err == nil) != (wantErr == nil) {
				t.Errorf("%s from %s: track err=%v, Transition err=%v", event, from, err, wantErr)
			}
		}
	}
}

func trackIn(t *testing.T, status core.DownloadStatus) *core.Track {
	t.Helper()
	track, err := core.NewTrack(core.NewTrackInput{
		UserId: ids.NewUserId(ids.Real()), Title: "Song", Artist: "Artist",
	}, func() time.Time { return time.Unix(1_700_000_000, 0) }, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	switch status {
	case core.AcquisitionPending:
	case core.AcquisitionReady:
		if err := track.MarkReady("audio/a.mp3", ids.Real); err != nil {
			t.Fatalf("MarkReady: %v", err)
		}
	case core.AcquisitionFailed:
		if err := track.MarkFailed("first failure"); err != nil {
			t.Fatalf("MarkFailed: %v", err)
		}
	}
	return track
}
