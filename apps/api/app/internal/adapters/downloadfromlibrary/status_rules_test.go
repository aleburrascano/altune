package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/download/downloadtest"
	"altune/api/library"
	"altune/api/shared/music"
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

	for _, event := range music.AcquisitionEvents() {
		for _, from := range music.AcquisitionStatuses() {
			wantNext, wantErr := library.Transition(from, event)

			next, err := downloadfromlibrary.Rules{}.Next(from, event)

			if next != wantNext || (err == nil) != (wantErr == nil) {
				t.Errorf("event %d from %d: Rules = %v, %v; library = %v, %v", event, from, next, err, wantNext, wantErr)
			}
		}
	}
}
