package domain_test

import (
	"altune/api/playback/internal/domain"
	"testing"
)

func TestRepeatMode_RoundTrip(t *testing.T) {
	for _, rm := range []domain.RepeatMode{domain.RepeatOff, domain.RepeatAll, domain.RepeatOne} {
		parsed, err := domain.ParseRepeatMode(rm.String())
		if err != nil {
			t.Fatalf("parse repeat mode %q: %v", rm.String(), err)
		}
		if parsed != rm {
			t.Errorf("round-trip %v -> %q -> %v", rm, rm.String(), parsed)
		}
	}
}

func TestRepeatMode_EmptyMeansOff(t *testing.T) {
	parsed, err := domain.ParseRepeatMode("")
	if err != nil {
		t.Fatalf("parse no repeat mode: %v", err)
	}
	if parsed != domain.RepeatOff {
		t.Errorf("RepeatMode = %v, want off when the client sends none", parsed)
	}
}
