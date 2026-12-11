package nearmiss

import (
	"altune/api/shared/correlation"
	"altune/api/shared/logging"
	"context"
)

func Current(ctx context.Context) correlation.ID {
	return logging.CorrelationIDOrNew(ctx)
}
