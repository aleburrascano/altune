package handler

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	sparkPoints  = 30
	sparkWindow  = time.Hour
	sparkRefresh = time.Minute
)

type sparkSource struct {
	cache   *SparkCache
	history History
	now     clock.Func
}

func (h *sparkSource) spark(ctx context.Context, b domain.Bucket, id domain.BucketID) []domain.SparkPoint {
	var spark []domain.SparkPoint
	_ = background.SafeRun(ctx, "overseer.shell.spark_panic", func() { spark = h.loadSpark(ctx, b, id) }, "bucket", id)
	return spark
}

func (h *sparkSource) loadSpark(ctx context.Context, b domain.Bucket, id domain.BucketID) []domain.SparkPoint {
	name := b.KeySeries()
	if name == "" {
		return nil
	}
	return h.cache.Load(ctx, string(id), func() ([]domain.SparkPoint, error) {
		return h.readSpark(ctx, string(id), name)
	})
}

func (h *sparkSource) readSpark(ctx context.Context, id, name string) ([]domain.SparkPoint, error) {
	to := h.now().UTC()
	points, err := h.queryTail(ctx, id, name, to.Add(-sparkWindow), to)
	if err != nil {
		return nil, err
	}
	spark := make([]domain.SparkPoint, len(points))
	for i, p := range points {
		spark[i] = domain.SparkPoint{At: p.At, V: p.Value}
	}
	return spark, nil
}

func (h *sparkSource) queryTail(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Point, error) {
	points, err := h.history.Tail(ctx, bucket, series, from, to, sparkPoints)
	if err != nil {
		return nil, fmt.Errorf("handler spark tail: %w", err)
	}
	return points, nil
}

type sparkEntry struct {
	mu        sync.Mutex
	points    []domain.SparkPoint
	fetchedAt time.Time
	failing   bool
}

type SparkCache struct {
	mu      sync.Mutex
	entries map[string]*sparkEntry
	now     clock.Func
}

func NewSparkCache(now clock.Func) *SparkCache {
	return &SparkCache{entries: map[string]*sparkEntry{}, now: now}
}

func (c *SparkCache) entry(id string) *sparkEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[id]
	if !ok {
		e = &sparkEntry{}
		c.entries[id] = e
	}
	return e
}

func (e *sparkEntry) noteFailure(ctx context.Context, id string, err error) {
	if e.failing {
		return
	}
	e.failing = true
	slog.WarnContext(ctx, "overseer.shell.spark_read_failed", "bucket", id, logging.KeyError, err)
}

func (c *SparkCache) Load(ctx context.Context, id string, read func() ([]domain.SparkPoint, error)) []domain.SparkPoint {
	e := c.entry(id)
	e.mu.Lock()
	defer e.mu.Unlock()

	now := c.now()
	if !e.fetchedAt.IsZero() && now.Sub(e.fetchedAt) < sparkRefresh {
		return e.points
	}

	points, err := read()
	if err != nil {
		e.noteFailure(ctx, id, err)
		return e.points
	}
	if e.failing {
		e.failing = false
		slog.InfoContext(ctx, "overseer.shell.spark_read_recovered", "bucket", id)
	}
	e.points, e.fetchedAt = points, now
	return e.points
}
