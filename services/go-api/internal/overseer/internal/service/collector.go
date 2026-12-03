package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/ports"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	defaultShutdownBudget = 15 * time.Second
	missedTicks           = 3
)

type Collector struct {
	deps    CollectorDeps
	collect cycleRecord
	rings   ringJournal
	down    map[domain.BucketID]bool
}

type CollectorDeps struct {
	Registry       *domain.Registry
	History        ports.Database
	Server         ports.Server
	BucketTimeout  time.Duration
	TickInterval   time.Duration
	ShutdownBudget time.Duration
	Now            clock.Func
	NewTicker      clock.TickerFunc
}

type cycleRecord struct {
	mu        sync.Mutex
	completed time.Time
	ok        int
	failed    int
}

func (c *cycleRecord) record(at time.Time, ok, failed int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.completed, c.ok, c.failed = at, ok, failed
}

func (c *cycleRecord) read() (completed time.Time, ok, failed int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.completed, c.ok, c.failed
}

func NewCollector(deps CollectorDeps) *Collector {
	return &Collector{
		deps:  deps,
		rings: ringJournal{log: deps.History},
		down:  map[domain.BucketID]bool{},
	}
}

func (a *Collector) Status() domain.CollectStatus {
	completed, ok, failed := a.collect.read()
	return domain.CollectStatus{
		Healthy:   !completed.IsZero() && a.deps.Now().Sub(completed) <= a.stalenessBudget(ok+failed),
		LastCycle: completed,
		OK:        ok,
		Failed:    failed,
	}
}

func (a *Collector) stalenessBudget(buckets int) time.Duration {
	return time.Duration(buckets)*a.deps.BucketTimeout + missedTicks*a.deps.TickInterval
}

func (a *Collector) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	a.wireSeries(ctx)
	pruned := a.startPruner(ctx)
	defer a.releaseHistory(ctx, cancel, pruned)

	a.rings.restore(ctx, a.deps.Registry)
	a.collectAll(ctx)
	a.startBuckets(ctx)
	ticked := a.startTickLoop(ctx)
	defer func() {
		cancel()
		a.awaitTickLoop(ctx, ticked)
	}()

	served := make(chan error, 1)
	background.Go(ctx, "overseer.serve", func() { served <- a.deps.Server.Serve() })

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
		slog.InfoContext(ctx, "overseer shutting down")
	}

	shutdownCtx, shutdownCancel := background.Detach(ctx, a.shutdownBudget())
	defer shutdownCancel()
	err := a.deps.Server.Shutdown(shutdownCtx)
	<-served
	return err
}

func (a *Collector) shutdownBudget() time.Duration {
	if a.deps.ShutdownBudget > 0 {
		return a.deps.ShutdownBudget
	}
	return defaultShutdownBudget
}

func (a *Collector) awaitTickLoop(ctx context.Context, ticked <-chan struct{}) {
	budget := a.shutdownBudget()
	waitCtx, cancel := background.Detach(ctx, budget)
	defer cancel()
	if !background.WaitWithin(waitCtx, func() { <-ticked }) {
		slog.WarnContext(ctx, "overseer.shutdown.tick_loop_did_not_stop", "budget", budget)
	}
}

func (a *Collector) startTickLoop(ctx context.Context) <-chan struct{} {
	return background.Go(ctx, "overseer.shutdown.tick_loop_panicked", func() { a.tickLoop(ctx) })
}

func (a *Collector) wireSeries(ctx context.Context) {
	for _, b := range a.deps.Registry.Buckets() {
		_ = background.SafeRun(ctx, "overseer.start.bucket_panic", func() { b.UseSeries(a.deps.History) }, "bucket", b.Meta().ID, "stage", "UseSeries")
	}
}

func (a *Collector) startPruner(ctx context.Context) <-chan struct{} {
	return background.Go(ctx, "overseer.prune.panicked", func() { a.deps.History.RunPruner(ctx) })
}

func (a *Collector) releaseHistory(ctx context.Context, cancel context.CancelFunc, pruned <-chan struct{}) {
	cancel()
	<-pruned
	for _, b := range a.deps.Registry.Buckets() {
		b.Wait()
	}
	flushCtx, flushCancel := background.Detach(ctx, a.shutdownBudget())
	defer flushCancel()
	a.rings.flushAndDetach(flushCtx)
	if err := a.deps.History.Close(); err != nil {
		slog.WarnContext(ctx, "history.close_failed", logging.KeyError, err)
	}
}

func (a *Collector) startBuckets(ctx context.Context) {
	for _, b := range a.deps.Registry.Buckets() {
		_ = background.SafeRun(ctx, "overseer.start.bucket_panic", func() { b.Start(ctx) }, "bucket", b.Meta().ID)
	}
}

func (a *Collector) tickLoop(ctx context.Context) {
	ticks, stop := a.deps.NewTicker(a.deps.TickInterval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			_ = background.SafeRun(ctx, "overseer.collect.tick_loop_panicked", func() { a.collectAll(ctx) })
		}
	}
}

func (a *Collector) collectAll(ctx context.Context) {
	var ok, failed int
	for _, b := range a.deps.Registry.Buckets() {
		id := b.Meta().ID
		if err := a.collectOne(ctx, b); err != nil {
			a.noteDown(ctx, id, err)
			failed++
			continue
		}
		a.noteUp(ctx, id)
		ok++
	}
	a.rings.persist(ctx)
	a.collect.record(a.deps.Now(), ok, failed)
	slog.DebugContext(ctx, "overseer.collect.cycle", "ok", ok, "failed", failed)
}

func (a *Collector) noteDown(ctx context.Context, id domain.BucketID, err error) {
	if a.down[id] {
		return
	}
	a.down[id] = true

	var panicErr *bucketPanicError
	if errors.As(err, &panicErr) {
		slog.ErrorContext(ctx, "overseer.collect.bucket_panic", "bucket", id, "stage", panicErr.stage, logging.KeyPanic, panicErr.value)
		return
	}
	slog.WarnContext(ctx, "overseer.collect.source_down", "bucket", id, logging.KeyError, err)
}

func (a *Collector) noteUp(ctx context.Context, id domain.BucketID) {
	if !a.down[id] {
		return
	}
	delete(a.down, id)
	slog.InfoContext(ctx, "overseer.collect.source_up", "bucket", id)
}

type bucketPanicError struct {
	stage string
	value any
}

func (e *bucketPanicError) Error() string {
	return fmt.Sprintf("bucket panicked in %s: %v", e.stage, e.value)
}

func (a *Collector) collectOne(ctx context.Context, b domain.Bucket) error {
	ctx, cancel := context.WithTimeout(ctx, a.deps.BucketTimeout)
	defer cancel()

	signals, err := safeCollect(ctx, b)
	if err != nil {
		return err
	}
	return safeStore(ctx, b, signals)
}

func safeCollect(ctx context.Context, b domain.Bucket) ([]domain.Signal, error) {
	var signals []domain.Signal
	var collectErr error
	if perr := background.Try("overseer.collect.bucket_panic", func() { signals, collectErr = b.Collect(ctx) }); perr != nil {
		return nil, bucketPanic("Collect", perr)
	}
	if collectErr != nil {
		return signals, fmt.Errorf("overseer safe collect: %w", collectErr)
	}
	return signals, nil
}

func safeStore(ctx context.Context, b domain.Bucket, signals []domain.Signal) error {
	if perr := background.Try("overseer.collect.bucket_panic", func() { b.Store(ctx, signals) }); perr != nil {
		return bucketPanic("Store", perr)
	}
	return nil
}

func bucketPanic(stage string, perr error) *bucketPanicError {
	return &bucketPanicError{stage: stage, value: panicValue(perr)}
}
