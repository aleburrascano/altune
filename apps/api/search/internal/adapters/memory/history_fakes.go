package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
)

type FakeHistoryWriter struct {
	InsertFn  func(ctx context.Context, entry *core.SearchHistoryEntry) error
	TrimToNFn func(ctx context.Context, userId ids.UserId, n int) error
}

func (f *FakeHistoryWriter) Insert(ctx context.Context, entry *core.SearchHistoryEntry) error {
	if f.InsertFn != nil {
		return f.InsertFn(ctx, entry)
	}
	return nil
}

func (f *FakeHistoryWriter) TrimToN(ctx context.Context, userId ids.UserId, n int) error {
	if f.TrimToNFn != nil {
		return f.TrimToNFn(ctx, userId, n)
	}
	return nil
}

type FakeHistoryReader struct {
	ListDistinctFn func(ctx context.Context, userId ids.UserId, limit int) ([]*core.SearchHistoryEntry, error)
}

func (f *FakeHistoryReader) ListDistinctRecent(ctx context.Context, userId ids.UserId, limit int) ([]*core.SearchHistoryEntry, error) {
	if f.ListDistinctFn != nil {
		return f.ListDistinctFn(ctx, userId, limit)
	}
	return nil, nil
}

type FakeHistoryEraser struct {
	EraseFn func(ctx context.Context, userId ids.UserId) error
}

func (f *FakeHistoryEraser) EraseSearchTextForUser(ctx context.Context, userId ids.UserId) error {
	if f.EraseFn != nil {
		return f.EraseFn(ctx, userId)
	}
	return nil
}

func NewClearHistory(t TB, eraser ports.HistoryEraser) *shell.ClearSearchHistoryService {
	t.Helper()
	svc, err := shell.NewClearSearchHistoryService(eraser, clock.Now)
	if err != nil {
		t.Fatalf("history.NewClearSearchHistoryService: %v", err)
	}
	return svc
}

func NewListHistory(t TB, reader ports.HistoryReader) *shell.ListSearchHistoryService {
	t.Helper()
	svc, err := shell.NewListSearchHistoryService(reader)
	if err != nil {
		t.Fatalf("history.NewListSearchHistoryService: %v", err)
	}
	return svc
}
