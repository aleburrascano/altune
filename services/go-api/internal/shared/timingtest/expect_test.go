package timingtest_test

import (
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestCancelAfter_CancelsTheContextOnceTheDelayHasPassed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := timingtest.CancelAfter(t.Context(), t, time.Second)

		time.Sleep(time.Second / 2)
		if ctx.Err() != nil {
			t.Fatalf("cancelled early: %v", ctx.Err())
		}
		time.Sleep(time.Second)

		if !errors.Is(ctx.Err(), context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", ctx.Err())
		}
	})
}

type recordingTB struct {
	testing.TB
	errors []string
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Error(args ...any) { r.errors = append(r.errors, "error") }

func (r *recordingTB) Errorf(string, ...any) { r.errors = append(r.errors, "errorf") }

func TestAfter_FiresOnceTheDurationHasPassed(t *testing.T) {
	const wait = 20 * time.Millisecond
	start := clock.Now()

	<-timingtest.After(wait)

	if elapsed := clock.Now().Sub(start); elapsed < wait {
		t.Fatalf("After fired %v in, want at least %v", elapsed, wait)
	}
}

func TestExpectPanic_AcceptsAPanicAndRefusesACalmReturn(t *testing.T) {
	panicked := &recordingTB{}
	timingtest.ExpectPanic(panicked, "should have panicked", func() { panic("boom") })
	calm := &recordingTB{}
	timingtest.ExpectPanic(calm, "should have panicked", func() {})

	if len(panicked.errors) != 0 {
		t.Errorf("a panic was reported as a failure: %v", panicked.errors)
	}
	if len(calm.errors) != 1 {
		t.Errorf("a calm return was reported %d times, want once", len(calm.errors))
	}
}

func TestExpectPanicContaining_ChecksTheMessageOfThePanic(t *testing.T) {
	match := &recordingTB{}
	timingtest.ExpectPanicContaining(match, "nil ticker", func() { panic("a nil ticker was passed") })
	wrong := &recordingTB{}
	timingtest.ExpectPanicContaining(wrong, "nil ticker", func() { panic("something else") })
	calm := &recordingTB{}
	timingtest.ExpectPanicContaining(calm, "nil ticker", func() {})

	if len(match.errors) != 0 {
		t.Errorf("a matching panic was reported as a failure: %v", match.errors)
	}
	if len(wrong.errors) != 1 || len(calm.errors) != 1 {
		t.Errorf("wrong message reported %d times and calm return %d times, want once each", len(wrong.errors), len(calm.errors))
	}
}
