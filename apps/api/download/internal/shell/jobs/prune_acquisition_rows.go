package jobs

import (
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"log/slog"
)

type AcquisitionRows struct {
	Outcomes   ports.RetentionPruner
	Rejections ports.RetentionPruner
	SentEvents ports.RetentionPruner
}

func PruneAcquisitionRows(rows AcquisitionRows, now clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		at := now.UTC()
		outcomesPruned, err := rows.Outcomes.Prune(ctx, at)
		if err != nil {
			return fmt.Errorf("prune acquisition outcomes: %w", err)
		}
		rejectionsPruned, err := rows.Rejections.Prune(ctx, at)
		if err != nil {
			return fmt.Errorf("prune acquisition rejections: %w", err)
		}
		eventsPruned, err := rows.SentEvents.Prune(ctx, at)
		if err != nil {
			return fmt.Errorf("prune sent pipeline events: %w", err)
		}
		if outcomesPruned+rejectionsPruned+eventsPruned > 0 {
			slog.InfoContext(ctx, "acquisition rows pruned",
				"outcome_rows", outcomesPruned, "rejection_rows", rejectionsPruned, "event_rows", eventsPruned)
		}
		return nil
	}
}
