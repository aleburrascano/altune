package probe

import (
	"altune/api/shared/logging"
	"context"
	"log/slog"
)

func Save(ctx context.Context, run func() error) error {
	err := run()
	if err != nil {
		slog.ErrorContext(ctx, "save failed", logging.KeyError, err)
		return err
	}
	return nil
}
