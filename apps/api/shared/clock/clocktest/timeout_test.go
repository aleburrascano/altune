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
			check(t, timeoutClock{timeout: clock.NewTimeout, advance: func(d time.Duration) {
				time.Sleep(d)
				synctest.Wait()
			}})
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

var errOuterSpent = errors.New("outer budget spent")

func TestTimeout_AnAdvancePastBothDeadlinesEndsTheInnerWithTheOutersCause(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		outer, cancelOuter := c.timeout(t.Context(), time.Minute, errOuterSpent)
		defer cancelOuter()
		inner, cancelInner := c.timeout(outer, time.Hour, errBudgetSpent)
		defer cancelInner()

		c.advance(2 * time.Hour)

		wantEnded(inner, t, "the inner context", ending{err: context.DeadlineExceeded, cause: errOuterSpent})
	})
}

func TestTimeout_AnOuterDeadlineReachesTheInnerThroughAPlainContext(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		outer, cancelOuter := c.timeout(t.Context(), time.Minute, errOuterSpent)
		defer cancelOuter()
		between, cancelBetween := context.WithCancel(outer)
		defer cancelBetween()
		inner, cancelInner := c.timeout(between, time.Hour, errBudgetSpent)
		defer cancelInner()

		c.advance(2 * time.Hour)

		wantEnded(between, t, "the plain context", ending{err: context.DeadlineExceeded, cause: errOuterSpent})
		wantEnded(inner, t, "the inner context", ending{err: context.DeadlineExceeded, cause: errOuterSpent})
	})
}

func TestTimeout_ABudgetSpentAfterTheParentWasCancelledChangesNothing(t *testing.T) {
	errShutdown := errors.New("shutdown")
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		parent, cancelParent := context.WithCancelCause(t.Context())
		ctx, cancel := c.timeout(parent, time.Minute, errBudgetSpent)
		defer cancel()

		cancelParent(errShutdown)
		c.advance(time.Minute)

		wantEnded(ctx, t, "the context", ending{err: context.Canceled, cause: errShutdown})
	})
}

func TestTimeout_ACancelAfterTheOuterDeadlineKeepsTheDeadline(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		outer, cancelOuter := c.timeout(t.Context(), time.Minute, errOuterSpent)
		defer cancelOuter()
		inner, cancelInner := c.timeout(outer, time.Hour, errBudgetSpent)

		c.advance(time.Minute)
		cancelInner()

		wantEnded(inner, t, "the inner context", ending{err: context.DeadlineExceeded, cause: errOuterSpent})
	})
}

func TestTimeout_TheFirstErrorIsTheOnlyOne(t *testing.T) {
	type nested struct {
		cancelInner context.CancelFunc
		cancelOuter context.CancelFunc
		advance     func(time.Duration)
	}
	endings := map[string]struct {
		innerBudget time.Duration
		first       func(nested)
		want        error
	}{
		"its own deadline":   {innerBudget: time.Minute, first: func(n nested) { n.advance(time.Minute) }, want: context.DeadlineExceeded},
		"its own cancel":     {innerBudget: time.Minute, first: func(n nested) { n.cancelInner() }, want: context.Canceled},
		"the outer cancel":   {innerBudget: time.Minute, first: func(n nested) { n.cancelOuter() }, want: context.Canceled},
		"the outer deadline": {innerBudget: 3 * time.Hour, first: func(n nested) { n.advance(time.Hour) }, want: context.DeadlineExceeded},
	}
	for name, tt := range endings {
		t.Run(name, func(t *testing.T) {
			onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
				outer, cancelOuter := c.timeout(t.Context(), time.Hour, errOuterSpent)
				defer cancelOuter()
				inner, cancelInner := c.timeout(outer, tt.innerBudget, errBudgetSpent)
				defer cancelInner()

				tt.first(nested{cancelInner: cancelInner, cancelOuter: cancelOuter, advance: c.advance})
				first, firstCause := inner.Err(), context.Cause(inner)
				if !errors.Is(first, tt.want) {
					t.Fatalf("first error = %v, want %v", first, tt.want)
				}

				for _, later := range []func(){cancelOuter, func() { c.advance(3 * time.Hour) }, cancelInner} {
					later()
					if !errors.Is(inner.Err(), first) || !errors.Is(context.Cause(inner), firstCause) {
						t.Errorf("error became %v (%v), want it to stay %v (%v)", inner.Err(), context.Cause(inner), first, firstCause)
					}
				}
			})
		})
	}
}

func TestTimeout_AnErrorIsNeverReportedBeforeDoneCloses(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		parent, cancelParent := context.WithCancel(t.Context())
		ctx, cancel := c.timeout(parent, time.Minute, errBudgetSpent)
		defer cancel()

		cancelParent()
		first := ctx.Err()
		select {
		case <-ctx.Done():
		default:
			t.Error("Err reports an ending while Done is still open")
		}
		c.advance(time.Minute)

		if !errors.Is(first, context.Canceled) || !errors.Is(ctx.Err(), context.Canceled) {
			t.Errorf("error went from %v to %v, want the parent's cancellation throughout", first, ctx.Err())
		}
	})
}

func TestTimeout_DoneIsClosedTheMomentAPlainParentIsCancelled(t *testing.T) {
	onEachTimeoutClock(t, func(t *testing.T, c timeoutClock) {
		parent, cancelParent := context.WithCancel(t.Context())
		ctx, cancel := c.timeout(parent, time.Minute, errBudgetSpent)
		defer cancel()

		cancelParent()

		select {
		case <-ctx.Done():
		default:
			t.Error("Done is still open after the parent was cancelled, want it closed at once")
		}
	})
}
