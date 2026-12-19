package pipeline

import (
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"log/slog"
	"time"
)

const maxLiveTempAge = AcquireTimeout + 15*time.Minute

func requireWorkspace(owner string, ws ports.ScratchFolder) error {
	return MissingPort(owner, "workspace", ws)
}

func SweepStaleTempDirs(ctx context.Context, ws ports.ScratchFolder, now clock.Func) {
	ws.SweepAbandoned(ctx, now().Add(-maxLiveTempAge))
}

func CleanupTemp(ctx context.Context, ws ports.ScratchFolder, ac *AcquisitionContext) {
	if ac.TempPath == "" {
		return
	}
	path := ac.TempDir
	if path == "" {
		path = ac.TempPath
	}
	removeScratch(ctx, ws, path)
}

func removeScratch(ctx context.Context, ws ports.ScratchFolder, path string) {
	if err := ws.Remove(path); err != nil {
		slog.WarnContext(ctx, "temp_cleanup_failed", logging.KeyPath, path, logging.KeyError, redact.LogError(err))
	}
}
