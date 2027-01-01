package background_test

import (
	"altune/api/shared/background"
	"altune/api/shared/timingtest"
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const loopStartWindow = 100 * time.Millisecond

const shutdownBudget = 2 * time.Second

func countingLoop(starts *atomic.Int64, exited chan<- struct{}) func(context.Context) {
	return func(ctx context.Context) {
		starts.Add(1)
		<-ctx.Done()
		exited <- struct{}{}
	}
}

func TestBackground_PauseResumeGate(t *testing.T) {
	var b background.Background

	if b.Paused() {
		t.Fatal("a fresh Background must not be paused")
	}

	b.Pause()
	if !b.Paused() {
		t.Fatal("Pause() must engage the gate")
	}

	b.Resume()
	if b.Paused() {
		t.Fatal("Resume() must clear the gate")
	}
}

func TestBackground_SecondSpawnStartsNoSecondLoop(t *testing.T) {
	var b background.Background
	var starts atomic.Int64
	exited := make(chan struct{}, 2)
	ctx, cancel := context.WithTimeout(t.Context(), shutdownBudget)
	defer cancel()

	b.Spawn(t.Context(), countingLoop(&starts, exited))
	b.Spawn(t.Context(), countingLoop(&starts, exited))
	b.Shutdown(ctx)

	if got := starts.Load(); got != 1 {
		t.Fatalf("two Spawns started %d loops, want 1", got)
	}
	select {
	case <-exited:
	case <-timingtest.After(loopStartWindow):
		t.Fatal("Shutdown returned with a loop still running")
	}
}

func TestBackground_ShutdownBeforeSpawnKeepsTheLoopFromRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b background.Background
		var starts atomic.Int64
		exited := make(chan struct{}, 1)
		ctx, cancel := context.WithTimeout(t.Context(), shutdownBudget)
		defer cancel()

		b.Shutdown(ctx)
		b.Spawn(t.Context(), countingLoop(&starts, exited))

		synctest.Wait()
		if got := starts.Load(); got != 0 {
			t.Fatalf("a loop spawned after Shutdown ran %d times, want 0", got)
		}
	})
}

func TestBackground_ConcurrentSpawnAndShutdownLeavesNoLoopRunning(t *testing.T) {
	var b background.Background
	var running atomic.Int64
	ctx, cancel := context.WithTimeout(t.Context(), shutdownBudget)
	defer cancel()

	both := timingtest.NewGroup(t)
	both.Go(t.Context(), func() {
		b.Spawn(t.Context(), func(loopCtx context.Context) {
			running.Add(1)
			<-loopCtx.Done()
			running.Add(-1)
		})
	})

	both.Go(t.Context(), func() {
		b.Shutdown(ctx)
	})

	both.Wait()

	if got := running.Load(); got != 0 {
		t.Fatalf("%d loops outlived a concurrent Spawn and Shutdown, want 0", got)
	}
}

func TestBackground_ShutdownWithinSaysWhetherTheLoopExitedInTime(t *testing.T) {
	cases := []struct {
		name  string
		spawn func(ctx context.Context, b *background.Background, stuck <-chan struct{})
		want  bool
	}{
		{"no loop was spawned", func(context.Context, *background.Background, <-chan struct{}) {}, true},
		{"the loop returns when cancelled", func(ctx context.Context, b *background.Background, _ <-chan struct{}) {
			b.Spawn(ctx, func(ctx context.Context) { <-ctx.Done() })
		}, true},
		{"the loop outlives the budget", func(ctx context.Context, b *background.Background, stuck <-chan struct{}) {
			b.Spawn(ctx, func(context.Context) { <-stuck })
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var b background.Background
				stuck := make(chan struct{})
				defer close(stuck)
				tc.spawn(t.Context(), &b, stuck)
				ctx, cancel := context.WithTimeout(t.Context(), shutdownBudget)
				defer cancel()

				if got := b.ShutdownWithin(ctx); got != tc.want {
					t.Fatalf("ShutdownWithin = %v when %s, want %v", got, tc.name, tc.want)
				}
			})
		})
	}
}
