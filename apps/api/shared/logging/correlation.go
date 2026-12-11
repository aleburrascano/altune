package logging

import (
	"altune/api/shared/correlation"
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

type correlationIDKey struct{}

func ContextWithCorrelationID(ctx context.Context, id correlation.ID) context.Context {
	return context.WithValue(ctx, correlationIDKey{}, id)
}

func CorrelationIDFromContext(ctx context.Context) correlation.ID {
	id, _ := ctx.Value(correlationIDKey{}).(correlation.ID)
	return id
}

func CorrelationIDOrNew(ctx context.Context) correlation.ID {
	if id := CorrelationIDFromContext(ctx); !id.IsZero() {
		return id
	}
	return correlation.New()
}

type jobRunKey struct{}

type jobRun struct {
	job   string
	runID string
}

func ContextWithJobRun(ctx context.Context, job, runID string) context.Context {
	return context.WithValue(ctx, jobRunKey{}, jobRun{job: job, runID: runID})
}

func CorrelationAttr(ctx context.Context) slog.Attr {
	return slog.String(KeyCorrelationID, CorrelationIDFromContext(ctx).String())
}

type correlationHandler struct {
	inner slog.Handler
}

func newCorrelationHandler(inner slog.Handler) *correlationHandler {
	return &correlationHandler{inner: inner}
}

func (h *correlationHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *correlationHandler) Handle(ctx context.Context, r slog.Record) error {
	var stamps []slog.Attr
	if id := CorrelationIDFromContext(ctx); !id.IsZero() && !recordHasKey(r, KeyCorrelationID) {
		stamps = append(stamps, slog.String(KeyCorrelationID, id.String()))
	}
	stamps = append(stamps, jobRunStamps(ctx, r)...)
	if span := trace.SpanContextFromContext(ctx); span.HasTraceID() && !recordHasKey(r, keyTraceID) {
		stamps = append(stamps, slog.String(keyTraceID, span.TraceID().String()))
	}
	stamps = append(stamps, requestFieldStamps(ctx, r)...)
	r = r.Clone()
	r.AddAttrs(stamps...)
	if err := h.inner.Handle(ctx, r); err != nil {
		return fmt.Errorf("handle: %w", err)
	}
	return nil
}

func jobRunStamps(ctx context.Context, r slog.Record) []slog.Attr {
	run, ok := ctx.Value(jobRunKey{}).(jobRun)
	if !ok {
		return nil
	}
	var stamps []slog.Attr
	if !recordHasKey(r, KeyJob) {
		stamps = append(stamps, slog.String(KeyJob, run.job))
	}
	if !recordHasKey(r, keyRunID) {
		stamps = append(stamps, slog.String(keyRunID, run.runID))
	}
	return stamps
}

func (h *correlationHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &correlationHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *correlationHandler) WithGroup(name string) slog.Handler {
	return &correlationHandler{inner: h.inner.WithGroup(name)}
}

func recordHasKey(r slog.Record, key string) bool {
	has := false
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == key {
			has = true
			return false
		}
		return true
	})
	return has
}
