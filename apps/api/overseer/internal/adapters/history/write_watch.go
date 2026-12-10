package history

import (
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"sync/atomic"
)

type writeWatch struct {
	writeFailing atomic.Bool
}

func (d *writeWatch) noteWrite(ctx context.Context, bucket, series string, err error) {
	if err == nil && d.writeFailing.CompareAndSwap(true, false) {
		slog.InfoContext(ctx, "history.write_recovered", "bucket", bucket, "series", series)
	}
	if err == nil {
		return
	}
	if d.writeFailing.CompareAndSwap(false, true) {
		slog.WarnContext(ctx, "history.write_failed", "bucket", bucket, "series", series, logging.KeyError, err)
	}
}
