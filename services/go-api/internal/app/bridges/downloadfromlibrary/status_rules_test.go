package downloadfromlibrary_test

import (
	"altune/go-api/internal/app/bridges/downloadfromlibrary"
	"altune/go-api/internal/download"
	"altune/go-api/internal/download/downloadtest"
	"altune/go-api/internal/library"
	"altune/go-api/internal/shared/music"
	"testing"
)

func TestFakeLedger_AnswersLikeTheBridgeForEveryStatusAndEvent(t *testing.T) {
	t.Parallel()

	fake := downloadtest.NewLedger()
	for _, event := range music.AcquisitionEvents() {
		for _, from := range music.AcquisitionStatuses() {
			wantNext, wantErr := downloadfromlibrary.Rules{}.Next(from, event)

			next, err := fake.Next(from, event)

			if next != wantNext || (err == nil) != (wantErr == nil) {
				t.Errorf("event %d from %s: fake = %s, %v; bridge = %s, %v", event, from, next, err, wantNext, wantErr)
			}
		}
	}
}

func TestRules_AnswerLikeTheLibraryForEveryStatusAndEvent(t *testing.T) {
	t.Parallel()

	events := map[download.TrackEvent]library.AcquisitionEvent{
		download.EventMarkReady:       library.EventMarkReady,
		download.EventReplaceAudio:    library.EventReplaceAudio,
		download.EventMarkFailed:      library.EventMarkFailed,
		download.EventFailPending:     library.EventFailPending,
		download.EventRevertToPending: library.EventRevertToPending,
	}
	statuses := map[download.TrackStatus]library.DownloadStatus{
		download.TrackPending: library.AcquisitionPending,
		download.TrackReady:   library.AcquisitionReady,
		download.TrackFailed:  library.AcquisitionFailed,
	}
	for event, libraryEvent := range events {
		for from, libraryFrom := range statuses {
			_, wantErr := library.Transition(libraryFrom, libraryEvent)

			_, err := downloadfromlibrary.Rules{}.Next(from, event)

			if (err == nil) != (wantErr == nil) {
				t.Errorf("event %d from %d: Rules err = %v, library err = %v", event, from, err, wantErr)
			}
		}
	}
}
