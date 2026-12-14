package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"slices"
)

func providerNames(records []capture.Record) []string {
	var names []string
	for _, rec := range records {
		for _, name := range GroupNames(rec) {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

func GroupNames(rec capture.Record) []string {
	var names []string
	for _, group := range rec.Providers {
		if name := groupName(group); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func groupName(group []domain.SearchResult) string {
	for _, r := range group {
		if len(r.Sources) > 0 {
			return string(r.Sources[0].Provider)
		}
	}
	return ""
}

func Without(groups [][]domain.SearchResult, name string) [][]domain.SearchResult {
	kept := make([][]domain.SearchResult, 0, len(groups))
	for _, g := range groups {
		if groupName(g) != name {
			kept = append(kept, g)
		}
	}
	return kept
}

func ScoreWithout(records []capture.Record, served Ranker) []Score {
	names := providerNames(records)
	scores := make([]Score, len(names))
	for i, name := range names {
		scores[i] = Score{Name: "without " + name, Taps: len(records)}
		for _, rec := range records {
			scores[i].add(resolveTap(rec).positionIn(served.Rank(Without(rec.Providers, name), rec.QueryNorm)))
		}
		scores[i].MRR /= float64(max(len(records), 1))
	}
	return scores
}
