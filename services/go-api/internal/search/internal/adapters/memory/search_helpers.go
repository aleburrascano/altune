package memory

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

type FakeProvider struct {
	Provider domain.ProviderName
	Results  []domain.SearchResult
	Err      error
	Delay    time.Duration
}

func (p *FakeProvider) Name() domain.ProviderName { return p.Provider }

func (p *FakeProvider) Search(ctx context.Context, _ string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	if p.Delay <= 0 {
		return p.Results, p.Err
	}
	if err := clock.Sleep(ctx, p.Delay); err != nil {
		return nil, fmt.Errorf("sleep: %w", err)
	}
	return p.Results, p.Err
}

func (p *FakeProvider) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	}
}

const fakeQueryLimit = 20

func NewQuery(t TB, raw string) *domain.SearchQuery {
	t.Helper()
	q, err := domain.NewSearchQuery(raw, map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	}, fakeQueryLimit)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func NewUser() ids.UserId {
	return ids.Source(ids.Real).NewUserId()
}

type PanickingEventStore struct{ Calls int32 }

func (p *PanickingEventStore) Append(context.Context, domain.InteractionEvent) error {
	atomic.AddInt32(&p.Calls, 1)
	panic("telemetry adapter bug")
}
