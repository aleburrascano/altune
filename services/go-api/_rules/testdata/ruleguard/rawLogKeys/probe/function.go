package probe

import "log/slog"

func Function() {
	slog.Warn("failed", "user_id", 7)
}
