package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/background"
	"altune/api/shared/random"
	"context"
	"fmt"
	"slices"
)

type RankingConfig struct {
	TailDemotion        bool
	CrossKindProminence bool
	Behavior            BehavioralScorer
	ExplorationRate     float64
	ExplorationDraw     random.Unit
}

type RankingExperiments struct {
	TailDemotion bool

	CrossKindProminence bool

	behavior BehavioralScorer

	ExplorationRate float64
	explorationDraw random.Unit

	bg *background.Tracker
}

func NewRankingExperiments(cfg RankingConfig, bg *background.Tracker) (*RankingExperiments, error) {
	if cfg.Behavior == nil {
		return nil, domain.ErrBehaviorRequired
	}
	return &RankingExperiments{
		TailDemotion:        cfg.TailDemotion,
		CrossKindProminence: cfg.CrossKindProminence,
		behavior:            cfg.Behavior,
		ExplorationRate:     cfg.ExplorationRate,
		explorationDraw:     cfg.ExplorationDraw,
		bg:                  bg,
	}, nil
}

func (r *RankingExperiments) RankOptions() RankOptions {
	return RankOptions{
		TailDemotion:        r.TailDemotion,
		CrossKindProminence: r.CrossKindProminence,
		Behavioral:          r.behavior.Snapshot(),
	}
}

func (r *RankingExperiments) MaybeExplore(ranked []domain.SearchResult) ([]domain.SearchResult, bool) {
	if r.ExplorationRate <= 0 || len(ranked) < 2 {
		return ranked, false
	}
	if r.explorationDraw() >= r.ExplorationRate {
		return ranked, false
	}
	out := slices.Clone(ranked)
	for i := len(out) - 1; i > 0; i-- {
		j := min(int(r.explorationDraw()*float64(i+1)), i)
		out[i], out[j] = out[j], out[i]
	}
	return out, true
}

func (r *RankingExperiments) RefreshBehavioralScores(ctx context.Context) error {
	if err := r.behavior.Refresh(ctx); err != nil {
		return fmt.Errorf("refresh: %w", err)
	}
	return nil
}
