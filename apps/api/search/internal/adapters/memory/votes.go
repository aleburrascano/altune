package memory

import "altune/api/search/internal/domain"

func SyntheticVotes() domain.Votes {
	names := domain.VoteFeatureNames()
	weights := map[string]float64{
		"rank:deezer":         1,
		"rank:applemusic":     1,
		"rank:itunes":         1,
		"rank:soundcloud":     1,
		"rank:spotify":        1,
		"rank:youtube":        1,
		"top_pick":            2,
		"relevance":           10,
		"low_confidence_tail": -2,
	}
	w := make([]float64, len(names))
	for i, name := range names {
		w[i] = weights[name]
	}
	votes, err := domain.NewVotes(names, w)
	if err != nil {
		return domain.Votes{}
	}
	return votes
}
