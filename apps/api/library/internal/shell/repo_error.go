package shell

import (
	"altune/api/library/internal/core"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

func wrapRepoError(ctx context.Context, op string, err error) error {
	if errors.Is(err, core.ErrDBTransient) {
		slog.WarnContext(ctx, "catalog.db_transient", "op", op, logging.KeyError, err)
		return fmt.Errorf("%s: %w", op, core.ErrCatalogTemporarilyUnavailable)
	}
	return fmt.Errorf("%s: %w", op, err)
}
