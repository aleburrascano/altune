package memory

import (
	"altune/api/search/internal/core/store"
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

type queuedRow struct {
	queued   store.Queued
	wantedAt time.Time
	order    int
	nextTry  time.Time
}

type StoreQueue struct {
	mu    sync.Mutex
	cap   int
	order int
	rows  map[store.Key]*queuedRow
	Err   error
}

func NewStoreQueue(capacity int) *StoreQueue {
	return &StoreQueue{cap: capacity, rows: map[store.Key]*queuedRow{}}
}

func (q *StoreQueue) Want(ctx context.Context, wanted []store.Wanted, now time.Time) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err := q.refusal(ctx); err != nil {
		return 0, err
	}
	refused := 0
	for _, w := range wanted {
		if _, known := q.rows[w.Key]; known {
			continue
		}
		if len(q.rows) >= q.cap {
			refused++
			continue
		}
		q.order++
		q.rows[w.Key] = &queuedRow{queued: store.Queued{Wanted: w}, wantedAt: now, order: q.order, nextTry: now}
	}
	return refused, nil
}

func (q *StoreQueue) Due(ctx context.Context, now time.Time, limit int) ([]store.Queued, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err := q.refusal(ctx); err != nil {
		return nil, err
	}
	var due []*queuedRow
	for _, row := range q.rows {
		if !row.nextTry.After(now) {
			due = append(due, row)
		}
	}
	slices.SortFunc(due, func(a, b *queuedRow) int {
		return cmp.Or(a.wantedAt.Compare(b.wantedAt), cmp.Compare(a.order, b.order))
	})
	out := make([]store.Queued, 0, min(len(due), limit))
	for _, row := range due[:min(len(due), limit)] {
		out = append(out, row.queued)
	}
	return out, nil
}

func (q *StoreQueue) Postpone(ctx context.Context, key store.Key, at time.Time, tries int) error {
	return q.change(ctx, key, func(row *queuedRow) { row.nextTry, row.queued.Tries = at, tries })
}

func (q *StoreQueue) CheckedChannel(ctx context.Context, key store.Key) error {
	return q.change(ctx, key, func(row *queuedRow) { row.queued.ChannelChecked = true })
}

func (q *StoreQueue) Finish(ctx context.Context, key store.Key) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err := q.refusal(ctx); err != nil {
		return err
	}
	delete(q.rows, key)
	return nil
}

func (q *StoreQueue) change(ctx context.Context, key store.Key, edit func(*queuedRow)) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err := q.refusal(ctx); err != nil {
		return err
	}
	if row, ok := q.rows[key]; ok {
		edit(row)
	}
	return nil
}

func (q *StoreQueue) refusal(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("memory store queue: %w", err)
	}
	return q.Err
}
