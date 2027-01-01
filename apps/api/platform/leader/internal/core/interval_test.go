package core_test

import (
	"altune/api/platform/leader/internal/core"
	"testing"
	"time"
)

func TestNewInterval_RefusesZeroAndLess(t *testing.T) {
	for _, length := range []time.Duration{0, -time.Nanosecond, -time.Hour} {
		if _, ok := core.NewInterval(length); ok {
			t.Errorf("NewInterval(%v) was accepted, want it refused", length)
		}
	}
}

func TestNewInterval_KeepsTheLengthItAccepts(t *testing.T) {
	i, ok := core.NewInterval(10 * time.Second)

	if !ok || i.Duration() != 10*time.Second {
		t.Fatalf("NewInterval(10s) = %v, %v, want 10s accepted", i.Duration(), ok)
	}
}
