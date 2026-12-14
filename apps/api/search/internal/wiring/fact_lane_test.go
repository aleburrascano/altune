package wiring_test

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/wiring"
	"errors"
	"fmt"
	"testing"
)

func TestBackgroundLane_RefusesWhatTheHostRefusedOrThePacerHeldBack(t *testing.T) {
	lane := wiring.BackgroundLane{}
	refused := []error{
		outbound.ErrNoSpareCapacity,
		fmt.Errorf("pace: %w", outbound.ErrNoSpareCapacity),
		fmt.Errorf("deezer album 1 detail: %w", outbound.StatusError{Status: 403}),
		fmt.Errorf("deezer album 1 detail: %w", outbound.StatusError{Status: 429}),
	}
	for _, err := range refused {
		if !lane.Refused(err) {
			t.Errorf("Refused(%v) = false, want the item kept for its next sighting", err)
		}
	}
}

func TestBackgroundLane_DoesNotCallOtherFailuresARefusal(t *testing.T) {
	lane := wiring.BackgroundLane{}
	for _, err := range []error{errors.New("boom"), outbound.StatusError{Status: 404}, outbound.StatusError{Status: 500}} {
		if lane.Refused(err) {
			t.Errorf("Refused(%v) = true, want a plain failure", err)
		}
	}
}
