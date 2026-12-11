package probe

import (
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

func Stage(ctx context.Context, run func() error) error {
	err := run()
	if err != nil {
		slog.ErrorContext(ctx, "stage failed", logging.KeyError, err)
		return fmt.Errorf("stage: %w", err)
	}
	return nil
}
