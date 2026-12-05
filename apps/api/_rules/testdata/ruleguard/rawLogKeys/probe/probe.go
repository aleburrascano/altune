package probe

import "log/slog"

func Method(logger *slog.Logger, err error) {
	logger.Info("failed", "error", err)
}
