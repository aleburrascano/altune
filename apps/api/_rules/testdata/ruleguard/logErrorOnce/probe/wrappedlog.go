package probe

import (
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

func Load(ctx context.Context, run func() (int, error)) (int, error) {
	n, err := run()
	if err != nil {
		slog.WarnContext(ctx, "load failed", logging.KeyError, fmt.Sprint(err))
		return 0, err
	}
	return n, nil
}
