package wiring_test

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/wiring"
	"errors"
	"fmt"
	"testing"
)

type upstreamStatusError int

func (u upstreamStatusError) Error() string       { return "refused upstream" }
func (u upstreamStatusError) UpstreamStatus() int { return int(u) }

func TestBackgroundLane_RefusesWhatTheHostRefusedOrThePacerHeldBack(t *testing.T) {
	lane := wiring.BackgroundLane{}
	refused := []error{
		outbound.ErrNoSpareCapacity,
		fmt.Errorf("pace: %w", outbound.ErrNoSpareCapacity),
		fmt.Errorf("deezer album 1 detail: %w", outbound.StatusError{Status: 403}),
		fmt.Errorf("deezer album 1 detail: %w", outbound.StatusError{Status: 429}),
		fmt.Errorf("a quota error in a 200 body: %w", upstreamStatusError(429)),
		fmt.Errorf("musicbrainz recording: %w", outbound.StatusError{Status: 503, Host: "musicbrainz.org"}),
	}
	for _, err := range refused {
		if !lane.Refused(err) {
			t.Errorf("Refused(%v) = false, want the item kept for its next sighting", err)
		}
	}
}

func TestBackgroundLane_DoesNotCallOtherFailuresARefusal(t *testing.T) {
	lane := wiring.BackgroundLane{}
	for _, err := range []error{errors.New("boom"), outbound.StatusError{Status: 404}, outbound.StatusError{Status: 500}, outbound.StatusError{Status: 503, Host: "api.deezer.com"}} {
		if lane.Refused(err) {
			t.Errorf("Refused(%v) = true, want a plain failure", err)
		}
	}
}
