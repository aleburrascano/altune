package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"time"
)

var _ ports.GeniusDetails = (*GeniusDetails)(nil)

type GeniusDetails struct {
	Err error
}

func NewGeniusDetails() *GeniusDetails {
	return &GeniusDetails{}
}

func (g *GeniusDetails) Details(ctx context.Context, songs []core.GeniusID, now time.Time) (map[core.GeniusID]unreleased.Detail, error) {
	return map[core.GeniusID]unreleased.Detail{}, nil
}

func (g *GeniusDetails) SaveDetail(ctx context.Context, song core.GeniusID, detail unreleased.Detail, now time.Time) error {
	return nil
}
