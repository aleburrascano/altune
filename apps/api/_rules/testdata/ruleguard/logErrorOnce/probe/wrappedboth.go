package probe

import (
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

func Both(ctx context.Context, run func() error) error {
	err := run()
	if err != nil {
		slog.ErrorContext(ctx, "both failed", logging.KeyError, fmt.Sprint(err))
		return fmt.Errorf("both: %w", err)
	}
	return nil
}
