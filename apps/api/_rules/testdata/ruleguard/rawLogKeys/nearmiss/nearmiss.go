package nearmiss

import "log/slog"

func Log(logger *slog.Logger) {
	logger.Info("done", "widget", 7)
	slog.Warn("done", "error_budget", 1)
}
