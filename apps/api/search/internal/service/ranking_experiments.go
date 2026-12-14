package service

import (
	"altune/api/shared/background"
)

type RankingConfig struct {
	Models *ModelHolder
}

type RankingExperiments struct {
	models *ModelHolder

	bg *background.Tracker
}

func NewRankingExperiments(cfg RankingConfig, bg *background.Tracker) *RankingExperiments {
	return &RankingExperiments{
		models: cfg.Models,
		bg:     bg,
	}
}

func (r *RankingExperiments) RankOptions() RankOptions {
	return RankOptions(r.models.Current())
}
