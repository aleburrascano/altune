package timingtest

import (
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func After(d time.Duration) <-chan time.Time {
	fired, _ := clock.NewTimer(d)
	return fired
}

func CancelAfter(ctx context.Context, t testing.TB, d time.Duration) context.Context {
	cancelled, cancel := context.WithCancel(ctx)
	t.Cleanup(cancel)
	fired, stop := clock.NewTimer(d)
	t.Cleanup(func() { stop() })
	background.Go(ctx, "cancel after", func() {
		select {
		case <-fired:
			cancel()
		case <-cancelled.Done():
		}
	})
	return cancelled
}

func ExpectPanic(t testing.TB, what string, fn func()) {
	t.Helper()
	if background.Try("expected panic", fn) == nil {
		t.Error(what)
	}
}

func ExpectPanicContaining(t testing.TB, want string, fn func()) {
	t.Helper()
	err := background.Try("expected panic", fn)
	var panicked *background.PanicError
	if !errors.As(err, &panicked) {
		t.Errorf("no panic, want one containing %q", want)
		return
	}
	if got := fmt.Sprint(panicked.Value); !strings.Contains(got, want) {
		t.Errorf("panic = %q, want it to contain %q", got, want)
	}
}
