package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"
)

var errJobPanicked = errors.New("unreleased job panicked")

type job struct {
	done  chan struct{}
	songs []domain.UnreleasedSong
	err   error
}

const warmTimeout = 5 * time.Second

type jobRunner struct {
	wait     time.Duration
	timeout  time.Duration
	newTimer clock.TimerFunc
	shutdown <-chan struct{}
	jobs     *background.Tracker
	mu       sync.Mutex
	inflight map[string]*job
}

func newJobRunner(cfg UnreleasedConfig, w Wiring) *jobRunner {
	return &jobRunner{
		wait:     cfg.Wait,
		timeout:  cfg.JobTimeout,
		newTimer: w.Timer,
		shutdown: w.Shutdown,
		jobs:     w.Jobs,
		inflight: map[string]*job{},
	}
}

func (s *jobRunner) warm(ctx context.Context, store ports.UnreleasedStore, artists []ArtistToRefresh) {
	s.jobs.Track(func() { s.runWarm(ctx, store, artists) })
}

func (s *jobRunner) cancelOnShutdown(ctx context.Context, cancel context.CancelFunc) (stop func()) {
	quit := make(chan struct{})
	background.Go(ctx, "unreleased.shutdown_watch", func() {
		select {
		case <-s.shutdown:
			cancel()
		case <-quit:
		}
	})
	return func() { close(quit) }
}

func (s *jobRunner) runWarm(requestCtx context.Context, store ports.UnreleasedStore, artists []ArtistToRefresh) {
	ctx, cancel := background.Detach(requestCtx, warmTimeout)
	defer cancel()
	defer s.cancelOnShutdown(ctx, cancel)()
	defer background.RecoverContext(ctx, "unreleased.warm_panic")
	seen := make(map[ports.UnreleasedArtistKey]bool, len(artists))
	for _, a := range artists {
		key := ports.UnreleasedArtistKey{Provider: a.Provider, ExternalID: a.ExternalID}
		name := strings.TrimSpace(a.Name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true
		if err := store.Record(ctx, key, name, a.Known); err != nil {
			slog.WarnContext(ctx, "unreleased.warm_record_failed", logging.KeyError, err)
		}
	}
}

func (s *jobRunner) awaitJob(ctx context.Context, j *job) (Lookup, error) {
	var deadline <-chan time.Time
	if s.wait > 0 {
		fires, stop := s.newTimer(s.wait)
		defer stop()
		deadline = fires
	}
	select {
	case <-j.done:
		return Lookup{Songs: j.songs}, j.err
	case <-deadline:
		return Lookup{Songs: []domain.UnreleasedSong{}, Pending: true}, nil
	case <-ctx.Done():
		return Lookup{}, ctx.Err()
	}
}

func (s *jobRunner) joinJob(ctx context.Context, key string, run func(context.Context) ([]domain.UnreleasedSong, error)) *job {
	s.mu.Lock()
	defer s.mu.Unlock()
	if running, ok := s.inflight[key]; ok {
		return running
	}
	j := &job{done: make(chan struct{})}
	s.inflight[key] = j
	s.jobs.Track(func() { s.runJob(ctx, key, j, run) })
	return j
}

func (s *jobRunner) runJob(requestCtx context.Context, key string, j *job, run func(context.Context) ([]domain.UnreleasedSong, error)) {
	ctx, cancel := background.DetachCancelable(requestCtx)
	defer cancel()
	defer s.cancelOnShutdown(ctx, cancel)()
	if s.timeout > 0 {
		var cancelTimeout context.CancelFunc
		ctx, cancelTimeout = context.WithTimeout(ctx, s.timeout)
		defer cancelTimeout()
	}
	defer func() {
		s.mu.Lock()
		delete(s.inflight, key)
		s.mu.Unlock()
		close(j.done)
	}()
	defer background.RecoverContext(ctx, "unreleased.job_panic", "key", key)
	j.err = errJobPanicked
	j.songs, j.err = run(ctx)
	if j.err != nil {
		slog.WarnContext(ctx, "unreleased.job_failed", "key", key, logging.KeyError, j.err)
	}
}
