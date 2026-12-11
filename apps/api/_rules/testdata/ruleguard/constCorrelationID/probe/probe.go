package probe

import (
	"altune/api/shared/logging"
	"context"
)

func Bind(ctx context.Context) context.Context {
	return logging.ContextWithCorrelationID(ctx, "fixed-id")
}
