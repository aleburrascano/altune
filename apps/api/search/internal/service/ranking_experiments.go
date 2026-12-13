package service

import (
	"altune/api/shared/background"
)

type RankingConfig struct {
	TailDemotion bool
}

type RankingExperiments struct {
	TailDemotion bool

	bg *background.Tracker
}

func NewRankingExperiments(cfg RankingConfig, bg *background.Tracker) *RankingExperiments {
	return &RankingExperiments{
		TailDemotion: cfg.TailDemotion,
		bg:           bg,
	}
}

func (r *RankingExperiments) RankOptions() RankOptions {
	return RankOptions{TailDemotion: r.TailDemotion}
}
