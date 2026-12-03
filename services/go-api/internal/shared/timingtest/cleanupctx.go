package timingtest

import (
	"altune/go-api/internal/shared/background"
	"context"
	"testing"
	"time"
)

const cleanupBudget = 30 * time.Second

func CleanupContext(t testing.TB) context.Context {
	return CleanupContextOf(t.Context(), t)
}

func CleanupContextOf(ctx context.Context, t testing.TB) context.Context {
	cleanupCtx, cancel := background.Detach(ctx, cleanupBudget)
	t.Cleanup(cancel)
	return cleanupCtx
}
