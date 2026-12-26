package history

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
)

type Lister struct {
	repo ports.HistoryReader
}

func NewLister(repo ports.HistoryReader) (*Lister, error) {
	return &Lister{repo: repo}, nil
}

func (s *Lister) List(context.Context, ids.UserId, int) ([]*core.SearchHistoryEntry, error) {
	return nil, nil
}
