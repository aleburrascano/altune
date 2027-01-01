package catalog

import (
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

type FeedDeps struct {
	Feed   ports.CatalogFeed
	Mirror ports.CatalogMirror
	Now    clock.Func
	Logger *slog.Logger
}

type Feed struct {
	d        FeedDeps
	mu       sync.Mutex
	stopped  error
	failures int
}

func NewFeed(d FeedDeps) (*Feed, error) {
	switch {
	case d.Feed == nil:
		return nil, ErrFeedRequired
	case d.Mirror == nil:
		return nil, ErrMirrorRequired
	case d.Now == nil:
		return nil, ErrClockRequired
	case d.Logger == nil:
		return nil, ErrLoggerRequired
	}
	return &Feed{d: d}, nil
}

func (f *Feed) Run(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	state, err := f.d.Mirror.State(ctx)
	if err != nil {
		return fmt.Errorf("search catalog feed: read the mirror's state: %w", err)
	}
	for range catalog.PacketsPerRun {
		next, applied := f.apply(ctx, state)
		if !applied {
			break
		}
		state = next
	}
	if state.Loaded && catalog.StatusOf(state, f.d.Now()) == catalog.StatusBehind {
		f.d.Logger.ErrorContext(ctx, "search.catalog.feed_behind", slog.Int64("replication", int64(state.Origin.Replication)), slog.Time("source_at", state.Origin.SourceAt))
	}
	if f.stopped != nil {
		return fmt.Errorf("search catalog feed: stopped until a restart: %w", f.stopped)
	}
	return nil
}

func (f *Feed) apply(ctx context.Context, state catalog.State) (catalog.State, bool) {
	step := catalog.FeedNext(state, f.stopped)
	if !step.Fetch {
		return state, false
	}
	packet, err := f.d.Feed.Packet(ctx, step.Packet)
	switch {
	case errors.Is(err, catalog.ErrPacketNotYet):
		return state, false
	case errors.Is(err, catalog.ErrFeedRefused):
		f.stop(ctx, step.Packet, err)
		return state, false
	case err != nil:
		f.fail(ctx, step.Packet, err)
		return state, false
	}
	err = catalog.Check(state, packet)
	if errors.Is(err, catalog.ErrSchemaChanged) {
		f.stop(ctx, step.Packet, err)
		return state, false
	}
	if err != nil {
		f.fail(ctx, step.Packet, err)
		return state, false
	}
	writes, err := catalog.WritesOf(packet.Changes)
	if err != nil {
		f.fail(ctx, step.Packet, err)
		return state, false
	}
	now := f.d.Now()
	if err := f.d.Mirror.Apply(ctx, catalog.Applied{Origin: packet.Origin, Writes: writes}, now); err != nil {
		f.fail(ctx, step.Packet, err)
		return state, false
	}
	f.failures = 0
	f.d.Logger.InfoContext(ctx, "search.catalog.packet_applied", slog.Int64("replication", int64(packet.Origin.Replication)), slog.Int("changes", len(packet.Changes)), slog.Int("writes", len(writes)))
	return catalog.State{Loaded: true, Origin: packet.Origin, AppliedAt: now}, true
}

func (f *Feed) stop(ctx context.Context, packet catalog.Sequence, err error) {
	f.stopped = err
	f.d.Logger.ErrorContext(ctx, "search.catalog.feed_stopped", slog.Int64("packet", int64(packet)), slog.String(logging.KeyError, err.Error()))
}

func (f *Feed) fail(ctx context.Context, packet catalog.Sequence, err error) {
	f.failures++
	attrs := []any{slog.Int64("packet", int64(packet)), slog.Int("failures", f.failures), slog.String(logging.KeyError, err.Error())}
	if f.failures == catalog.FailuresBeforeAlert {
		f.d.Logger.ErrorContext(ctx, "search.catalog.feed_failing", attrs...)
		return
	}
	f.d.Logger.WarnContext(ctx, "search.catalog.packet_failed", attrs...)
}
