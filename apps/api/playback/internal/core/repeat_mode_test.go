package core_test

import (
	"altune/api/playback/internal/core"
	"testing"
)

func TestRepeatMode_RoundTrip(t *testing.T) {
	for _, rm := range []core.RepeatMode{core.RepeatOff, core.RepeatAll, core.RepeatOne} {
		parsed, err := core.ParseRepeatMode(rm.String())
		if err != nil {
			t.Fatalf("parse repeat mode %q: %v", rm.String(), err)
		}
		if parsed != rm {
			t.Errorf("round-trip %v -> %q -> %v", rm, rm.String(), parsed)
		}
	}
}

func TestRepeatMode_EmptyMeansOff(t *testing.T) {
	parsed, err := core.ParseRepeatMode("")
	if err != nil {
		t.Fatalf("parse no repeat mode: %v", err)
	}
	if parsed != core.RepeatOff {
		t.Errorf("RepeatMode = %v, want off when the client sends none", parsed)
	}
}
