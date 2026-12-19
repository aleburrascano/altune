package clocktest_test

import (
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var errBudgetSpent = errors.New("budget spent")

type timeoutClock struct {
	timeout clock.TimeoutFunc
	advance func(time.Duration)
}

func onEachTimeoutClock(t *testing.T, check func(t *testing.T, c timeoutClock)) {
	t.Helper()
	t.Run("real", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			check(t, timeoutClock{timeout: clock.NewTimeout, advance: time.Sleep})
		})
	})
	t.Run("manual", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			m := clocktest.NewManual(start)
			check(t, timeoutClock{timeout: m.Timeout(), advance: m.Advance})
		})
	})
}

type ending struct {
	err   error
	cause error
}

func wantEnded(ctx context.Context, t *testing.T, name string, want ending) {
	t.Helper()
	synctest.Wait()
	select {
	case <-ctx.Done():
	default:
		t.Fatalf("%s is still open, want it ended with %v", name, want.err)
	}
	if !errors.Is(ctx.Err(), want.err) || !errors.Is(context.Cause(ctx), want.cause) {
		t.Errorf("%s ended with err %v and cause %v, want %v and %v", name, ctx.Err(), context.Cause(ctx), want.err, want.cause)
	}
}

func TestTimeout_EndsAtItsBudgetAndTellsItsChildrenTheCause(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		ctx, cancel := c.timeout(t.Context(), time.Minute, errBudgetSpent)
		defer cancel()
		child, cancelChild := context.WithCancel(ctx)
		defer cancelChild()

		c.advance(59 * time.Second)
		synctest.Wait()
		if ctx.Err() != nil || child.Err() != nil {
			t.Fatalf("ended a second early: %v, child %v", ctx.Err(), child.Err())
		}
		c.advance(time.Second)

		wantEnded(ctx, t, "the context", ending{err: context.DeadlineExceeded, cause: errBudgetSpent})
		wantEnded(child, t, "its child", ending{err: context.DeadlineExceeded, cause: errBudgetSpent})
	})
}

func TestTimeout_WithNoCauseReportsTheDeadline(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		ctx, cancel := c.timeout(t.Context(), time.Second, nil)
		defer cancel()

		c.advance(time.Second)

		wantEnded(ctx, t, "the context", ending{err: context.DeadlineExceeded, cause: context.DeadlineExceeded})
	})
}

func TestTimeout_ASpentBudgetEndsAtOnce(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		ctx, cancel := c.timeout(t.Context(), 0, errBudgetSpent)
		defer cancel()

		wantEnded(ctx, t, "the context", ending{err: context.DeadlineExceeded, cause: errBudgetSpent})
	})
}

func TestTimeout_CancelBeforeTheBudgetIsACancellation(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		ctx, cancel := c.timeout(t.Context(), time.Minute, errBudgetSpent)

		cancel()
		c.advance(time.Hour)

		wantEnded(ctx, t, "the context", ending{err: context.Canceled, cause: context.Canceled})
	})
}

func TestTimeout_EndsWithItsParentAndKeepsTheParentsCause(t *testing.T) {
	errShutdown := errors.New("shutdown")
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		parent, cancelParent := context.WithCancelCause(t.Context())
		ctx, cancel := c.timeout(parent, time.Minute, errBudgetSpent)
		defer cancel()

		cancelParent(errShutdown)

		wantEnded(ctx, t, "the context", ending{err: context.Canceled, cause: errShutdown})
		late, cancelLate := c.timeout(parent, time.Minute, errBudgetSpent)
		defer cancelLate()
		wantEnded(late, t, "a context of an ended parent", ending{err: context.Canceled, cause: errShutdown})
	})
}

func TestTimeout_ReportsTheEarlierDeadlineAndItsParentsValues(t *testing.T) {
	type key struct{}
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		outer, cancelOuter := c.timeout(context.WithValue(t.Context(), key{}, "kept"), time.Minute, nil)
		defer cancelOuter()
		inner, cancelInner := c.timeout(outer, time.Hour, nil)
		defer cancelInner()

		outerDeadline, _ := outer.Deadline()
		innerDeadline, ok := inner.Deadline()

		if !ok || !innerDeadline.Equal(outerDeadline) {
			t.Errorf("inner deadline = %v (set %v), want the outer one %v", innerDeadline, ok, outerDeadline)
		}
		if inner.Value(key{}) != "kept" {
			t.Errorf("value = %v, want the parent's", inner.Value(key{}))
		}
	})
}
