package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/background"
)

type RankingConfig struct {
	Matcher domain.Matcher
	Votes   domain.Votes
}

type RankingExperiments struct {
	Matcher domain.Matcher
	Votes   domain.Votes

	bg *background.Tracker
}

func NewRankingExperiments(cfg RankingConfig, bg *background.Tracker) *RankingExperiments {
	return &RankingExperiments{
		Matcher: cfg.Matcher,
		Votes:   cfg.Votes,
		bg:      bg,
	}
}

func (r *RankingExperiments) RankOptions() RankOptions {
	return RankOptions{Matcher: r.Matcher, Votes: r.Votes}
}
