package memory

import "altune/api/search/internal/domain"

const syntheticCutoff = 0.5

func SyntheticMatcher() domain.Matcher {
	names := domain.PairFeatureNames()
	weights := map[string]float64{
		"title_token_jaccard":  4,
		"title_trigram_cosine": 4,
		"version_labels_equal": 6,
		"lead_credit_equal":    2,
		"credit_token_jaccard": 1,
		"length_delta_log":     -1,
		"own_ids_differ":       -3,
	}
	params := domain.MatcherParams{
		Features: names,
		Weights:  make([]float64, len(names)),
		Means:    make([]float64, len(names)),
		Scales:   make([]float64, len(names)),
		Bias:     -15,
		Cutoff:   syntheticCutoff,
	}
	for i, name := range names {
		params.Weights[i] = weights[name]
		params.Scales[i] = 1
	}
	m, err := domain.NewMatcher(params)
	if err != nil {
		return domain.Matcher{}
	}
	return m
}
