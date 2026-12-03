package logging_test

import (
	"altune/go-api/internal/shared/logging"
	"log/slog"
	"os"
	"testing"
)

func setupLogger(t *testing.T, level string) (*slog.Logger, *logging.RingBuffer, func() string) {
	t.Helper()
	return setupLoggerWith(t, logging.Setup, level)
}

func setupDevelopmentLogger(t *testing.T, level string) (*slog.Logger, *logging.RingBuffer, func() string) {
	t.Helper()
	return setupLoggerWith(t, logging.SetupDevelopment, level)
}

func setupLoggerWith(t *testing.T, setup func(string) *logging.RingBuffer, level string) (*slog.Logger, *logging.RingBuffer, func() string) {
	t.Helper()
	stdout, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatalf("create stdout file: %v", err)
	}
	prevDefault := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(prevDefault)
		_ = stdout.Close()
	})
	ring := setupWritingTo(stdout, setup, level)
	return slog.Default(), ring, func() string { return readFile(t, stdout.Name()) }
}

func setupWritingTo(stdout *os.File, setup func(string) *logging.RingBuffer, level string) *logging.RingBuffer {
	realStdout := os.Stdout
	os.Stdout = stdout
	defer func() { os.Stdout = realStdout }()
	return setup(level)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}
