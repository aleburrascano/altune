package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/ports"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/logging"
	"context"
	"log/slog"
	"sync"
	"time"
)

const restoreBudget = 5 * time.Second

type trackedRing struct {
	bucket domain.BucketID
	name   string
	ring   *domain.RingStore
	saved  int
}

type ringJournal struct {
	mu      sync.Mutex
	log     ports.Signals
	tracked []trackedRing
}

func (j *ringJournal) restore(ctx context.Context, registry *domain.Registry) {
	ctx, cancel := context.WithTimeout(ctx, restoreBudget)
	defer cancel()
	var tracked []trackedRing
	for _, b := range registry.Buckets() {
		tracked = append(tracked, j.restoreBucket(ctx, b)...)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.tracked = tracked
}

func (j *ringJournal) restoreBucket(ctx context.Context, b domain.Bucket) []trackedRing {
	var tracked []trackedRing
	bucket := b.Meta().ID
	for name, ring := range safeRings(ctx, bucket, b) {
		if ring == nil {
			continue
		}
		tracked = append(tracked, trackedRing{bucket: bucket, name: name, ring: ring, saved: j.restoreRing(ctx, bucket, name, ring)})
	}
	return tracked
}

func (j *ringJournal) restoreRing(ctx context.Context, bucket domain.BucketID, name string, ring *domain.RingStore) int {
	saved, err := j.log.LoadSignals(ctx, bucket, name, ring.Cap())
	if err != nil {
		slog.WarnContext(ctx, "overseer.restore.ring_failed", "bucket", bucket, "ring", name, logging.KeyError, err)
		return 0
	}
	ring.Restore(saved)
	return ring.Cursor()
}

func safeRings(ctx context.Context, bucket domain.BucketID, b domain.Bucket) map[string]*domain.RingStore {
	var rings map[string]*domain.RingStore
	_ = background.SafeRun(ctx, "overseer.start.bucket_panic", func() { rings = b.Rings() }, "bucket", bucket, "stage", "Rings")
	return rings
}

func (j *ringJournal) persist(ctx context.Context) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.appendFresh(ctx)
}

func (j *ringJournal) flushAndDetach(ctx context.Context) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.appendFresh(ctx)
	j.tracked = nil
}

func (j *ringJournal) appendFresh(ctx context.Context) {
	for i := range j.tracked {
		t := &j.tracked[i]
		fresh, added := t.ring.AddedSince(t.saved)
		j.log.AppendSignals(ctx, t.bucket, t.name, t.ring.Cap(), fresh)
		t.saved = added
	}
}
