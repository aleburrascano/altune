package memory

import (
	"altune/api/search/internal/core/store"
	"context"
	"time"
)

type StoreQueue struct {
	cap  int
	rows map[store.Key]store.Queued
	Err  error
}

func NewStoreQueue(capacity int) *StoreQueue {
	return &StoreQueue{cap: capacity, rows: map[store.Key]store.Queued{}}
}

func (q *StoreQueue) Want(ctx context.Context, wanted []store.Wanted, now time.Time) (int, error) {
	return 0, nil
}

func (q *StoreQueue) Due(ctx context.Context, now time.Time, limit int) ([]store.Queued, error) {
	return nil, nil
}

func (q *StoreQueue) Postpone(ctx context.Context, key store.Key, at time.Time, tries int) error {
	return nil
}

func (q *StoreQueue) CheckedChannel(ctx context.Context, key store.Key) error {
	return nil
}

func (q *StoreQueue) Finish(ctx context.Context, key store.Key) error {
	return nil
}
