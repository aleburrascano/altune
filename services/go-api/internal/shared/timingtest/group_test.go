package timingtest_test

import (
	"altune/go-api/internal/shared/timingtest"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGroup_WaitReturnsOnlyOnceEveryGoroutineHasFinished(t *testing.T) {
	var done atomic.Int64
	group := timingtest.NewGroup(t)

	for range 50 {
		group.Go(t.Context(), func() { done.Add(1) })
	}
	group.Wait()

	if got := done.Load(); got != 50 {
		t.Errorf("finished = %d, want 50", got)
	}
}

func TestGroup_RunsGoroutinesThatWaitOnEachOtherAtTheSameTime(t *testing.T) {
	ping, pong := make(chan struct{}), make(chan struct{})
	group := timingtest.NewGroup(t)

	group.Go(t.Context(), func() { ping <- struct{}{}; <-pong })
	group.Go(t.Context(), func() { <-ping; pong <- struct{}{} })

	group.Wait()
}

func TestGroup_ReportsAPanickedGoroutineInsteadOfCrashingTheTest(t *testing.T) {
	recorder := &capturingTB{TB: t}
	group := timingtest.NewGroup(recorder)

	group.Go(t.Context(), func() { panic("boom") })
	group.Wait()

	if len(recorder.reports) != 1 || !strings.Contains(recorder.reports[0], "boom") {
		t.Errorf("reports = %v, want one naming the panic", recorder.reports)
	}
}

type capturingTB struct {
	testing.TB
	reports []string
}

func (c *capturingTB) Helper() {}

func (c *capturingTB) Errorf(format string, args ...any) {
	c.reports = append(c.reports, fmt.Sprintf(format, args...))
}
