package handler

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

const defaultSeriesRange = "1h"

type seriesRange struct {
	window   time.Duration
	byMinute bool
}

const (
	day  = 24 * time.Hour
	week = 7 * day
)

var seriesRanges = map[string]seriesRange{
	"1h":  {window: time.Hour},
	"24h": {window: day},
	"7d":  {window: week, byMinute: true},
}

type History interface {
	Names(ctx context.Context, bucket string) ([]string, error)
	Query(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Point, error)
	Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Minute, error)
	Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]domain.Point, error)
}

type seriesEndpoint struct {
	registry Registry
	history  History
	now      clock.Func
}

func (h *seriesEndpoint) handleSeries(w http.ResponseWriter, r *http.Request) {
	id := domain.BucketID(httpserver.URLParam(r, "id"))
	if _, ok := h.registry.Get(id); !ok {
		writeError(w, http.StatusNotFound, "unknown bucket")
		return
	}
	rangeName, span, ok := parseSeriesRange(r.URL.RawQuery)
	if !ok {
		writeError(w, http.StatusBadRequest, "range must be one of 1h, 24h, 7d")
		return
	}
	to := h.now().UTC()
	series, err := h.readSeries(r.Context(), string(id), h.pointReader(span), to.Add(-span.window), to)
	if err != nil {
		slog.ErrorContext(r.Context(), "overseer.shell.series_read_failed", "bucket", id, "range", rangeName, logging.KeyError, err)
		writeError(w, http.StatusServiceUnavailable, "history read failed")
		return
	}
	writeJSON(w, http.StatusOK, seriesDTO{Bucket: string(id), Range: rangeName, Series: series})
}

func parseSeriesRange(rawQuery string) (string, seriesRange, bool) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", seriesRange{}, false
	}
	values := query["range"]
	switch len(values) {
	case 0:
		return defaultSeriesRange, seriesRanges[defaultSeriesRange], true
	case 1:
		span, ok := seriesRanges[values[0]]
		return values[0], span, ok
	default:
		return "", seriesRange{}, false
	}
}

type pointReader func(ctx context.Context, bucket, series string, from, to time.Time) ([]seriesPointDTO, error)

func (h *seriesEndpoint) pointReader(span seriesRange) pointReader {
	if span.byMinute {
		return minuteAverages(h.history)
	}
	return rawPoints(h.history)
}

func rawPoints(reader History) pointReader {
	return func(ctx context.Context, bucket, series string, from, to time.Time) ([]seriesPointDTO, error) {
		points, err := reader.Query(ctx, bucket, series, from, to)
		if err != nil {
			return nil, fmt.Errorf("handler raw points: %w", err)
		}
		wire := make([]seriesPointDTO, 0, len(points))
		for _, p := range points {
			wire = append(wire, seriesPointDTO{At: p.At.UTC(), V: p.Value})
		}
		return wire, nil
	}
}

func minuteAverages(reader History) pointReader {
	return func(ctx context.Context, bucket, series string, from, to time.Time) ([]seriesPointDTO, error) {
		minutes, err := reader.Minutes(ctx, bucket, series, from, to)
		if err != nil {
			return nil, fmt.Errorf("handler minute averages: %w", err)
		}
		wire := make([]seriesPointDTO, 0, len(minutes))
		for _, m := range minutes {
			wire = append(wire, seriesPointDTO{At: m.At.UTC(), V: m.Avg, Min: &m.Min, Max: &m.Max})
		}
		return wire, nil
	}
}

func (h *seriesEndpoint) readSeries(ctx context.Context, bucket string, read pointReader, from, to time.Time) (map[string][]seriesPointDTO, error) {
	names, err := h.history.Names(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("handler read series: %w", err)
	}
	series := make(map[string][]seriesPointDTO, len(names))
	for _, name := range names {
		points, err := read(ctx, bucket, name, from, to)
		if err != nil {
			return nil, err
		}
		series[name] = points
	}
	return series, nil
}
