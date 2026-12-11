package nearmiss

import (
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

func ReturnOnly(run func() error) error {
	if err := run(); err != nil {
		return fmt.Errorf("return only: %w", err)
	}
	return nil
}

func LogAndRecover(ctx context.Context, run func() error) bool {
	err := run()
	if err != nil {
		slog.WarnContext(ctx, "recovered", logging.KeyError, err)
		return false
	}
	return true
}

func LogAFact(ctx context.Context, run func() error) error {
	err := run()
	if err != nil {
		slog.WarnContext(ctx, "run failed, giving up")
		return err
	}
	return nil
}
