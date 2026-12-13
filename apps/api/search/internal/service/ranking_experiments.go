package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/background"
	"altune/api/shared/random"
	"slices"
)

type RankingConfig struct {
	TailDemotion    bool
	ExplorationRate float64
	ExplorationDraw random.Unit
}

type RankingExperiments struct {
	TailDemotion bool

	ExplorationRate float64
	explorationDraw random.Unit

	bg *background.Tracker
}

func NewRankingExperiments(cfg RankingConfig, bg *background.Tracker) *RankingExperiments {
	return &RankingExperiments{
		TailDemotion:    cfg.TailDemotion,
		ExplorationRate: cfg.ExplorationRate,
		explorationDraw: cfg.ExplorationDraw,
		bg:              bg,
	}
}

func (r *RankingExperiments) RankOptions() RankOptions {
	return RankOptions{TailDemotion: r.TailDemotion}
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
