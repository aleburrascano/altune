package logging

import (
	"altune/api/shared/clock"
	"io"
	"log/slog"
	"os"
	"strings"
)

func Setup(logLevel string) *RingBuffer {
	return SetupTo(os.Stdout, logLevel)
}

func SetupDevelopment(logLevel string) *RingBuffer {
	return SetupDevelopmentTo(os.Stdout, logLevel)
}

func SetupTo(w io.Writer, logLevel string) *RingBuffer {
	return install(logLevel, func(level slog.Level) slog.Handler { return jsonHandler(w, level) }, clock.Now)
}

func SetupDevelopmentTo(w io.Writer, logLevel string) *RingBuffer {
	return install(logLevel, func(level slog.Level) slog.Handler { return prettyHandlerFor(w, level) }, clock.Now)
}

func jsonHandler(w io.Writer, level slog.Level) slog.Handler {
	return slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})
}

func prettyHandlerFor(w io.Writer, level slog.Level) slog.Handler {
	return &prettyHandler{
		level:     level,
		w:         w,
		addSource: true,
	}
}

func install(logLevel string, newBase func(slog.Level) slog.Handler, now clock.Func) *RingBuffer {
	base := newBase(parseLevel(logLevel))

	ring := mustNewRingBuffer(logRingCapacity, now)
	slog.SetDefault(slog.New(newCorrelationHandler(newRingHandler(base, ring))))
	return ring
}

func parseLevel(s string) slog.Level {
	switch strings.ToUpper(s) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
