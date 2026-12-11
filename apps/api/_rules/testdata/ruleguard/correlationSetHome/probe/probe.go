package probe

import (
	"altune/api/shared/correlation"
	"altune/api/shared/logging"
	"context"
)

func Replace(ctx context.Context, id correlation.ID) context.Context {
	return logging.ContextWithCorrelationID(ctx, id)
}
