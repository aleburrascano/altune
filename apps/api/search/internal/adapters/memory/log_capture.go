package memory

import (
	"altune/api/shared/logging"
	"bytes"
	"log/slog"
	"strings"
)

func CaptureLogs(t TB) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	t.Cleanup(logging.Swap(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	return &buf
}

func LoggedEvent(t TB, buf *bytes.Buffer, msg string) string {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if strings.Contains(line, `"msg":"`+msg+`"`) {
			return line
		}
	}
	t.Fatalf("expected a %q event, got:\n%s", msg, buf.String())
	return ""
}

func CaptureProductionLogs(t TB) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	t.Cleanup(logging.Swap(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))))
	return &buf
}
