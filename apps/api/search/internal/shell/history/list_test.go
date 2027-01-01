package history_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/history"
	"altune/api/search/internal/ports"
	shellhistory "altune/api/search/internal/shell/history"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
	"time"
)

func newLister(t *testing.T, repo ports.HistoryReader) *shellhistory.Lister {
	t.Helper()
	svc, err := shellhistory.NewLister(repo)
	if err != nil {
		t.Fatalf("NewLister: %v", err)
	}
	return svc
}

func TestLister_List(t *testing.T) {
	userID := ids.NewUserId(ids.Real())

	fixedEntries := []*history.SearchHistoryEntry{
		{
			ID:         ids.NewEntityId(),
			UserId:     userID,
			Query:      "radiohead",
			QueryNorm:  "radiohead",
			ExecutedAt: clock.Now().UTC(),
		},
		{
			ID:         ids.NewEntityId(),
			UserId:     userID,
			Query:      "queen",
			QueryNorm:  "queen",
			ExecutedAt: clock.Now().UTC().Add(-time.Hour),
		},
	}

	tests := []struct {
		name      string
		repo      *memory.FakeHistoryReader
		limit     int
		wantCount int
		wantErr   bool
	}{
		{
			name: "happy path returns entries",
			repo: &memory.FakeHistoryReader{
				ListDistinctFn: func(_ context.Context, _ ids.UserId, limit int) ([]*history.SearchHistoryEntry, error) {
					if limit != 5 {
						t.Errorf("expected limit 5, got %d", limit)
					}
					return fixedEntries, nil
				},
			},
			limit:     5,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name: "zero limit defaults to 10",
			repo: &memory.FakeHistoryReader{
				ListDistinctFn: func(_ context.Context, _ ids.UserId, limit int) ([]*history.SearchHistoryEntry, error) {
					if limit != 10 {
						t.Errorf("expected default limit 10, got %d", limit)
					}
					return nil, nil
				},
			},
			limit:     0,
			wantCount: 0,
			wantErr:   false,
		},
		{
			name: "negative limit defaults to 10",
			repo: &memory.FakeHistoryReader{
				ListDistinctFn: func(_ context.Context, _ ids.UserId, limit int) ([]*history.SearchHistoryEntry, error) {
					if limit != 10 {
						t.Errorf("expected default limit 10 for negative input, got %d", limit)
					}
					return nil, nil
				},
			},
			limit:     -1,
			wantCount: 0,
			wantErr:   false,
		},
		{
			name: "repo error propagates",
			repo: &memory.FakeHistoryReader{
				ListDistinctFn: func(_ context.Context, _ ids.UserId, _ int) ([]*history.SearchHistoryEntry, error) {
					return nil, errors.New("db unavailable")
				},
			},
			limit:   5,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries, err := newLister(t, tt.repo).List(t.Context(), userID, tt.limit)

			switch {
			case tt.wantErr && err == nil:
				t.Error("expected error, got nil")
			case !tt.wantErr && err != nil:
				t.Errorf("expected no error, got %v", err)
			case !tt.wantErr && len(entries) != tt.wantCount:
				t.Errorf("expected %d entries, got %d", tt.wantCount, len(entries))
			}
		})
	}
}

func TestNewLister_RefusesAMissingRepository(t *testing.T) {
	svc, err := shellhistory.NewLister(nil)

	if svc != nil || !errors.Is(err, core.ErrHistoryCollaboratorRequired) {
		t.Fatalf("got (%v, %v), want a refusal wrapping history.ErrCollaboratorRequired", svc, err)
	}
}
