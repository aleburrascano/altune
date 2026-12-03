package timingtest_test

import (
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/timingtest"
	"testing"
	"time"
)

func TestCleanupContext_IsLiveAndBoundedInsideACleanupWhereTheTestContextIsDone(t *testing.T) {
	var testCtxErr, cleanupCtxErr error
	var remaining time.Duration
	var bounded bool

	t.Run("inner", func(inner *testing.T) {
		inner.Cleanup(func() {
			testCtxErr = inner.Context().Err()
			ctx := timingtest.CleanupContext(inner)
			cleanupCtxErr = ctx.Err()
			var deadline time.Time
			deadline, bounded = ctx.Deadline()
			remaining = deadline.Sub(clock.Now())
		})
	})

	if testCtxErr == nil {
		t.Fatal("the test context was live inside the cleanup, so the helper proves nothing")
	}
	if cleanupCtxErr != nil {
		t.Errorf("cleanup context error = %v, want nil", cleanupCtxErr)
	}
	if !bounded || remaining <= 0 || remaining > time.Minute {
		t.Errorf("cleanup context deadline in %v (set %v), want a bounded one within a minute", remaining, bounded)
	}
}
