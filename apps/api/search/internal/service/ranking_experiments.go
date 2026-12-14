package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/background"
)

type RankingConfig struct {
	TailDemotion bool
	Matcher      domain.Matcher
}

type RankingExperiments struct {
	TailDemotion bool
	Matcher      domain.Matcher

	bg *background.Tracker
}

func NewRankingExperiments(cfg RankingConfig, bg *background.Tracker) *RankingExperiments {
	return &RankingExperiments{
		TailDemotion: cfg.TailDemotion,
		Matcher:      cfg.Matcher,
		bg:           bg,
	}
}

func (r *RankingExperiments) RankOptions() RankOptions {
	return RankOptions{TailDemotion: r.TailDemotion, Matcher: r.Matcher}
}
