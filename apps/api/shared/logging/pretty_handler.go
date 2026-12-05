package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	colorReset   = "\033[0m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	colorGray    = "\033[90m"
	colorWhite   = "\033[97m"
)

type prettyHandler struct {
	level     slog.Level
	w         io.Writer
	mu        sync.Mutex
	attrs     []slog.Attr
	group     string
	addSource bool
}

func (h *prettyHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func writeSource(b *strings.Builder, pc uintptr) {
	if pc == 0 {
		return
	}
	frames := runtime.CallersFrames([]uintptr{pc})
	f, _ := frames.Next()
	if f.Function == "" {
		return
	}
	fmt.Fprintf(b, " %s@%s%s %s%s:%d%s",
		colorMagenta, shortFuncName(f.Function), colorReset,
		colorGray, shortFilePath(f.File), f.Line, colorReset,
	)
}

func (h *prettyHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	timestamp := r.Time.Format("15:04:05.000")
	level, levelColor := formatLevel(r.Level)

	var b strings.Builder

	fmt.Fprintf(&b, "%s%s%s %s%-5s%s %s%s%s",
		colorGray, timestamp, colorReset,
		levelColor, level, colorReset,
		colorWhite, r.Message, colorReset,
	)

	if h.addSource {
		writeSource(&b, r.PC)
	}

	for _, a := range h.attrs {
		writeAttr(&b, a, "")
	}
	r.Attrs(func(a slog.Attr) bool {
		writeAttr(&b, a, h.group)
		return true
	})

	b.WriteByte('\n')
	_, err := io.WriteString(h.w, b.String())
	if err != nil {
		return fmt.Errorf("write log record: %w", err)
	}
	return nil
}

func (h *prettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	qualified := make([]slog.Attr, 0, len(attrs))
	for _, a := range attrs {
		qualified = append(qualified, slog.Attr{Key: h.group + a.Key, Value: a.Value})
	}
	return &prettyHandler{
		level:     h.level,
		w:         h.w,
		attrs:     append(append([]slog.Attr{}, h.attrs...), qualified...),
		group:     h.group,
		addSource: h.addSource,
	}
}

func (h *prettyHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &prettyHandler{
		level:     h.level,
		w:         h.w,
		attrs:     h.attrs,
		group:     h.group + name + ".",
		addSource: h.addSource,
	}
}

func formatLevel(level slog.Level) (string, string) {
	switch {
	case level >= slog.LevelError:
		return "ERROR", colorRed
	case level >= slog.LevelWarn:
		return "WARN ", colorYellow
	case level >= slog.LevelInfo:
		return "INFO ", colorGreen
	default:
		return "DEBUG", colorBlue
	}
}

func writeAttr(b *strings.Builder, a slog.Attr, prefix string) {
	if a.Equal(slog.Attr{}) {
		return
	}

	key := prefix + a.Key
	value := a.Value.Resolve()
	if value.Kind() == slog.KindGroup {
		for _, ga := range value.Group() {
			writeAttr(b, ga, key+".")
		}
		return
	}

	text := value.String()
	switch value.Kind() {
	case slog.KindTime:
		text = value.Time().Format(time.RFC3339)
	case slog.KindDuration:
		text = value.Duration().String()
	case slog.KindAny, slog.KindBool, slog.KindFloat64, slog.KindInt64, slog.KindString,
		slog.KindUint64, slog.KindGroup, slog.KindLogValuer:
	}
	fmt.Fprintf(b, " %s%s%s=%s%s%s",
		colorCyan, key, colorReset,
		colorGray, text, colorReset)
}

func shortFuncName(full string) string {
	if idx := strings.LastIndex(full, "/"); idx >= 0 {
		full = full[idx+1:]
	}
	if idx := strings.Index(full, "."); idx >= 0 {
		full = full[idx+1:]
	}
	full = strings.TrimPrefix(full, "(*")
	full = strings.TrimSuffix(full, ")")
	full = strings.Replace(full, ").", ".", 1)
	return full
}

func shortFilePath(full string) string {
	parts := strings.Split(filepath.ToSlash(full), "/")
	if len(parts) <= 2 {
		return full
	}
	return strings.Join(parts[len(parts)-2:], "/")
}
