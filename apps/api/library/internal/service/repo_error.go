package service

import (
	"altune/api/library/internal/domain"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

func wrapRepoError(ctx context.Context, op string, err error) error {
	if errors.Is(err, domain.ErrDBTransient) {
		slog.WarnContext(ctx, "catalog.db_transient", "op", op, logging.KeyError, err)
		return fmt.Errorf("%s: %w", op, domain.ErrCatalogTemporarilyUnavailable)
	}
	return fmt.Errorf("%s: %w", op, err)
}
