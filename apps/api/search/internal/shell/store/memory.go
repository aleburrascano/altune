package store

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	albumcore "altune/api/search/internal/core/album"
	artistcore "altune/api/search/internal/core/artist"
	findcore "altune/api/search/internal/core/find"
	storecore "altune/api/search/internal/core/store"
)

var (
	ErrFactsRequired    = errors.New("search store: the facts store is required")
	ErrQueueRequired    = errors.New("search store: the queue is required")
	ErrLauncherRequired = errors.New("search store: a launcher is required")
	ErrClockRequired    = errors.New("search store: a clock is required")
	ErrLoggerRequired   = errors.New("search store: a logger is required")
	ErrTimeoutRequired  = errors.New("search store: the read and write timeouts must be positive")
)

type Launcher interface {
	LaunchWithin(parent context.Context, label string, budget time.Duration, fn func(ctx context.Context)) bool
}

type MemoryDeps struct {
	Facts        ports.StoreFacts
	Queue        ports.StoreQueue
	Launcher     Launcher
	Now          clock.Func
	Logger       *slog.Logger
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type Memory struct {
	d MemoryDeps
}

func NewMemory(d MemoryDeps) (*Memory, error) {
	switch {
	case d.Facts == nil:
		return nil, ErrFactsRequired
	case d.Queue == nil:
		return nil, ErrQueueRequired
	case d.Launcher == nil:
		return nil, ErrLauncherRequired
	case d.Now == nil:
		return nil, ErrClockRequired
	case d.Logger == nil:
		return nil, ErrLoggerRequired
	case d.ReadTimeout <= 0 || d.WriteTimeout <= 0:
		return nil, ErrTimeoutRequired
	}
	return &Memory{d: d}, nil
}

func (m *Memory) Recall(ctx context.Context, copies findcore.Copies) (findcore.Copies, error) {
	keys := storecore.KeysOf(copies)
	if len(keys) == 0 {
		return copies, nil
	}
	readCtx, cancel := context.WithTimeout(ctx, m.d.ReadTimeout)
	defer cancel()
	recalled, err := m.d.Facts.Recall(readCtx, keys)
	if stop := callerStop(ctx); err != nil && stop != nil {
		return copies, stop
	}
	if err != nil {
		m.d.Logger.WarnContext(ctx, "search.store.recall_failed", slog.Int("keys", len(keys)), slog.String(logging.KeyError, err.Error()))
		return copies, nil
	}
	return storecore.Enrich(copies, recalled, m.d.Now()), nil
}

func (m *Memory) Remember(ctx context.Context, slate findcore.Slate) (findcore.Slate, error) {
	m.queue(ctx, "search.store.remember", storecore.WantedOf(slate))
	return slate, nil
}

func (m *Memory) queue(ctx context.Context, label string, wanted []storecore.Wanted) {
	if len(wanted) == 0 {
		return
	}
	m.d.Launcher.LaunchWithin(ctx, label, m.d.WriteTimeout, func(bgCtx context.Context) {
		refused, err := m.d.Queue.Want(bgCtx, wanted, m.d.Now())
		switch {
		case err != nil:
			m.d.Logger.WarnContext(bgCtx, "search.store.remember_failed", slog.Int("items", len(wanted)), slog.String(logging.KeyError, err.Error()))
		case refused > 0:
			m.d.Logger.InfoContext(bgCtx, "search.store.queue_full", slog.Int("refused", refused))
		}
	})
}

func (m *Memory) RecallArtist(ctx context.Context, page artistcore.Page) (artistcore.Known, error) {
	known := artistcore.Known{Page: page, Stored: artistcore.Stored{At: m.d.Now()}}
	keys := releaseKeysOf(page)
	readCtx, cancel := context.WithTimeout(ctx, m.d.ReadTimeout)
	defer cancel()
	releases, err := m.d.Facts.Recall(readCtx, keys)
	if err == nil {
		known.Stored.Artist, err = m.d.Facts.ArtistFacts(readCtx, page.Channel.ID())
	}
	if err == nil {
		known.Stored.Appearances, err = m.d.Facts.Appearances(readCtx, page.Channel.ID())
	}
	if stop := callerStop(ctx); err != nil && stop != nil {
		return artistcore.Known{Page: page, Stored: artistcore.Stored{At: known.Stored.At}}, stop
	}
	if err != nil {
		m.d.Logger.WarnContext(ctx, "search.store.recall_artist_failed", slog.Int("keys", len(keys)+1), slog.String(logging.KeyError, err.Error()))
		return artistcore.Known{Page: page, Stored: artistcore.Stored{At: known.Stored.At}}, nil
	}
	known.Stored.Releases = releases
	return known, nil
}

func releaseKeysOf(page artistcore.Page) []storecore.Key {
	items := slices.Concat(page.Albums.Items, page.Singles.Items)
	keys := make([]storecore.Key, 0, len(items))
	for _, item := range items {
		if key, ok := storecore.KeyOf(findcore.ResultOf(item)); ok {
			keys = append(keys, key)
		}
	}
	return keys
}

func callerStop(ctx context.Context) error {
	if ctx.Err() == nil {
		return nil
	}
	return fmt.Errorf("read the search store: the caller stopped: %w", context.Cause(ctx))
}

func (m *Memory) RememberArtist(ctx context.Context, view artistcore.View) (artistcore.View, error) {
	m.queue(ctx, "search.store.remember_artist", artistcore.WantedOf(view))
	return view, nil
}

func (m *Memory) RecallAlbum(ctx context.Context, known albumcore.Known) (albumcore.Known, error) {
	known.At = m.d.Now()
	readCtx, cancel := context.WithTimeout(ctx, m.d.ReadTimeout)
	defer cancel()
	facts, err := m.d.Facts.AlbumFacts(readCtx, known.Page.ID.ExternalID())
	if stop := callerStop(ctx); err != nil && stop != nil {
		return known, stop
	}
	if err != nil {
		m.d.Logger.WarnContext(ctx, "search.store.recall_album_failed", slog.String(logging.KeyError, err.Error()))
		return known, nil
	}
	known.Stored = facts
	return known, nil
}

func (m *Memory) RememberAlbum(ctx context.Context, view albumcore.View) (albumcore.View, error) {
	m.queue(ctx, "search.store.remember_album", albumcore.WantedOf(view))
	return view, nil
}

type NoMemory struct{}

func (NoMemory) RecallAlbum(_ context.Context, known albumcore.Known) (albumcore.Known, error) {
	return known, nil
}

func (NoMemory) RememberAlbum(_ context.Context, view albumcore.View) (albumcore.View, error) {
	return view, nil
}

func (NoMemory) RecallArtist(_ context.Context, page artistcore.Page) (artistcore.Known, error) {
	return artistcore.Known{Page: page}, nil
}

func (NoMemory) RememberArtist(_ context.Context, view artistcore.View) (artistcore.View, error) {
	return view, nil
}

func (NoMemory) Recall(_ context.Context, copies findcore.Copies) (findcore.Copies, error) {
	return copies, nil
}

func (NoMemory) Remember(_ context.Context, slate findcore.Slate) (findcore.Slate, error) {
	return slate, nil
}
