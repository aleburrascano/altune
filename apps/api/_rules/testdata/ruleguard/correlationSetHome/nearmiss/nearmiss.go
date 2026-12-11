package nearmiss

import (
	"altune/api/shared/logging"
	"context"
)

func Read(ctx context.Context) string {
	return logging.CorrelationIDFromContext(ctx).String()
}
