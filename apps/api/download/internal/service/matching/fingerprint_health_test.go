package matching_test

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service/matching"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"testing"
)

type scriptedIdentifier struct {
	ports.AudioIdentifier
	err error
}

func (s scriptedIdentifier) Identify(context.Context, string, music.TrackLength) (domain.RecordingMatch, error) {
	return domain.RecordingMatch{}, s.err
}

func TestTracker_VerifiedStaysFalseUntilALookupSucceeds(t *testing.T) {
	failing := matching.NewFingerprintHealth(scriptedIdentifier{err: errors.New("invalid api key")})
	working := matching.NewFingerprintHealth(scriptedIdentifier{})

	_, _ = failing.Identify(t.Context(), "a.opus", music.TrackLength{})
	_, _ = working.Identify(t.Context(), "a.opus", music.TrackLength{})

	if failing.Verified() {
		t.Error("Verified() = true after only failed lookups, want false")
	}
	if !working.Verified() {
		t.Error("Verified() = false after a successful lookup, want true")
	}
}

type sequencedIdentifier struct {
	ports.AudioIdentifier
	errs []error
	next int
}

func (s *sequencedIdentifier) Identify(context.Context, string, music.TrackLength) (domain.RecordingMatch, error) {
	err := s.errs[s.next]
	s.next++
	return domain.RecordingMatch{}, err
}

func TestTracker_VerifiedFollowsTheLatestLookup(t *testing.T) {
	throttled := fmt.Errorf("acoustid lookup: %w", domain.ErrIdentifyThrottled)
	tracker := matching.NewFingerprintHealth(&sequencedIdentifier{errs: []error{
		nil, throttled, errors.New("invalid api key"), throttled, nil,
	}})
	steps := []struct {
		name string
		want bool
	}{
		{"success", true},
		{"throttled after success", true},
		{"failure after success", false},
		{"throttled after failure", false},
		{"success after failure", true},
	}
	for _, step := range steps {
		_, _ = tracker.Identify(t.Context(), "a.opus", music.TrackLength{})
		if got := tracker.Verified(); got != step.want {
			t.Errorf("Verified() after %s = %v, want %v", step.name, got, step.want)
		}
	}
}
