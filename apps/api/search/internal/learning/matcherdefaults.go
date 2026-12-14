package learning

func DefaultMatcherOptions() MatcherOptions {
	return MatcherOptions{
		Folds:      5,
		InnerFolds: 3,
		Lambdas:    []float64{1e-7, 1e-6, 1e-5, 1e-4, 1e-3},
		Quantiles: []float64{
			0, 0.0025, 0.005, 0.01, 0.02, 0.03, 0.04,
			0.05, 0.10, 0.15, 0.20, 0.25, 0.30, 0.35, 0.40, 0.45, 0.50,
			0.55, 0.60, 0.65, 0.70, 0.75, 0.80, 0.85, 0.90, 0.95,
		},
	}
}
