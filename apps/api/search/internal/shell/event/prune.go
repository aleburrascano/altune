package event

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"log/slog"
)

func Prune(pruner ports.EventRetention, clk clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		pruned, err := pruner.PruneEvents(ctx, clk.UTC())
		if err != nil {
			return fmt.Errorf("prune discovery events: %w", err)
		}
		if pruned > 0 {
			slog.InfoContext(ctx, "discovery events pruned", "rows", pruned)
		}
		return nil
	}
}
