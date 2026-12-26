package history

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
)

type Clearer struct {
	repo ports.HistoryEraser
	now  clock.Func
}

func NewClearer(repo ports.HistoryEraser, now clock.Func) (*Clearer, error) {
	return &Clearer{repo: repo, now: now}, nil
}

func MustNewClearer(repo ports.HistoryEraser, now clock.Func) *Clearer {
	s, err := NewClearer(repo, now)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *Clearer) Clear(context.Context, ids.UserId) error {
	return nil
}
