package background_test

import (
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"testing"
	"time"
)

func TestDetach_OutlivesTheRequestAndKeepsItsCorrelationID(t *testing.T) {
	request, cancelRequest := context.WithCancel(logging.ContextWithCorrelationID(t.Context(), "corr-detach-1"))
	detached, cancel := background.Detach(request, time.Minute)
	defer cancel()

	cancelRequest()

	if err := detached.Err(); err != nil {
		t.Fatalf("detached ctx err = %v after the request ended, want nil", err)
	}
	if got := logging.CorrelationIDFromContext(detached); got != "corr-detach-1" {
		t.Errorf("corr id = %q, want the request's", got)
	}
}

func TestDetach_EndsAtItsOwnBudget(t *testing.T) {
	detached, cancel := background.Detach(t.Context(), 10*time.Millisecond)
	defer cancel()

	select {
	case <-detached.Done():
	case <-timingtest.After(5 * time.Second):
		t.Fatal("detached ctx did not end at its budget")
	}
	if !errors.Is(detached.Err(), context.DeadlineExceeded) {
		t.Errorf("err = %v, want DeadlineExceeded", detached.Err())
	}
}

func TestDetach_DeadlineIsTheBudgetNotTheRequests(t *testing.T) {
	request, cancelRequest := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancelRequest()
	before := clock.Now()
	detached, cancel := background.Detach(request, time.Hour)
	defer cancel()

	deadline, ok := detached.Deadline()
	if !ok || deadline.Before(before.Add(59*time.Minute)) {
		t.Errorf("deadline = %v (set %v), want about an hour from now", deadline, ok)
	}
}

func TestDetachWith_EndsWhenTheClockItWasGivenReachesTheBudget(t *testing.T) {
	manual := clocktest.NewManual(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
	request, cancelRequest := context.WithCancel(logging.ContextWithCorrelationID(t.Context(), "corr-detach-3"))
	detached, cancel := background.DetachWith(request, manual.Timeout(), time.Minute)
	defer cancel()

	cancelRequest()
	if err := detached.Err(); err != nil {
		t.Fatalf("detached ctx err = %v after the request ended, want nil", err)
	}
	manual.Advance(time.Minute)

	if !errors.Is(detached.Err(), context.DeadlineExceeded) {
		t.Errorf("err = %v at the budget, want DeadlineExceeded", detached.Err())
	}
	if got := logging.CorrelationIDFromContext(detached); got != "corr-detach-3" {
		t.Errorf("corr id = %q, want the request's", got)
	}
}

func TestDetachCancelable_KeepsTheRequestsValuesButNotItsCancellation(t *testing.T) {
	request, cancelRequest := context.WithCancel(logging.ContextWithCorrelationID(t.Context(), "corr-detach-2"))
	detached, cancel := background.DetachCancelable(request)
	defer cancel()

	cancelRequest()

	if err := detached.Err(); err != nil {
		t.Fatalf("detached ctx err = %v after the request ended, want nil", err)
	}
	if got := logging.CorrelationIDFromContext(detached); got != "corr-detach-2" {
		t.Errorf("corr id = %q, want the request's", got)
	}
}

func TestDetachCancelable_EndsWhenItsOwnCancelIsCalled(t *testing.T) {
	detached, cancel := background.DetachCancelable(t.Context())

	cancel()

	if !errors.Is(detached.Err(), context.Canceled) {
		t.Errorf("err = %v, want Canceled", detached.Err())
	}
}

func TestDetachCancelable_HasNoDeadline(t *testing.T) {
	request, cancelRequest := context.WithTimeout(t.Context(), time.Minute)
	defer cancelRequest()
	detached, cancel := background.DetachCancelable(request)
	defer cancel()

	if deadline, ok := detached.Deadline(); ok {
		t.Errorf("deadline = %v, want none", deadline)
	}
}

func TestWaitWithin_TrueWhenTheWaitEndsFirst(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	if !background.WaitWithin(ctx, func() {}) {
		t.Fatal("WaitWithin = false for a wait that returned at once")
	}
}

func TestWaitWithin_FalseWhenTheDeadlineEndsFirst(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	release := make(chan struct{})
	defer close(release)

	if background.WaitWithin(ctx, func() { <-release }) {
		t.Fatal("WaitWithin = true while the wait was still blocked")
	}
}
