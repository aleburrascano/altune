package learning

import (
	"fmt"
	"slices"
)

type VotesOptions struct {
	Folds      int
	InnerFolds int
	Lambdas    []float64
	Drops      []float64
	Refusals   []float64
}

func DefaultVotesOptions() VotesOptions {
	return VotesOptions{
		Folds:      5,
		InnerFolds: 3,
		Lambdas:    []float64{1e-4, 1e-3, 1e-2, 1e-1, 1},
		Drops:      []float64{0, 0.1, 0.2, 0.3, 0.4, 0.5},
		Refusals:   []float64{0.25, 0.5, 1, 2},
	}
}

func (o VotesOptions) validate() error {
	if o.Folds < 2 || o.InnerFolds < 2 || len(o.Lambdas) == 0 || len(o.Drops) == 0 {
		return fmt.Errorf("%w: folds need at least 2, and lambdas and drop probabilities at least one value", ErrVotesOptions)
	}
	for _, d := range o.Drops {
		if d < 0 || d >= 1 {
			return fmt.Errorf("%w: a drop probability is at least 0 and below 1, got %v", ErrVotesOptions, d)
		}
	}
	for _, w := range o.Refusals {
		if w <= 0 {
			return fmt.Errorf("%w: a refusal weight is above 0 (0 is always tried), got %v", ErrVotesOptions, w)
		}
	}
	return nil
}

func foldTaps(taps []tap, k int) folding {
	groups := make([]string, 0, len(taps))
	for _, t := range taps {
		groups = append(groups, t.group)
	}
	return foldGroups(groups, k)
}

func splitTaps(f folding, taps []tap, held int) (train, test []tap) {
	return splitFold(f, taps, func(t tap) string { return t.group }, held)
}

type choice struct {
	Lambda  float64
	Drop    float64
	Refusal float64
}

type tally struct {
	sum   float64
	count int
}

func choose(taps []tap, opt VotesOptions, folds, width int) (choice, error) {
	cv := foldTaps(taps, folds)
	var best choice
	bestLoss := 0.0
	first := true
	for _, drop := range opt.Drops {
		for _, lambda := range opt.Lambdas {
			loss, err := heldOutLoss(taps, cv, width, choice{Lambda: lambda, Drop: drop})
			if err != nil {
				return choice{}, err
			}
			if first || loss < bestLoss {
				best, bestLoss, first = choice{Lambda: lambda, Drop: drop}, loss, false
			}
		}
	}
	return chooseRefusal(taps, cv, opt, width, best, bestLoss)
}

func chooseRefusal(taps []tap, cv folding, opt VotesOptions, width int, best choice, bestLoss float64) (choice, error) {
	if !slices.ContainsFunc(taps, func(t tap) bool { return t.refusal }) {
		return best, nil
	}
	for _, weight := range opt.Refusals {
		candidate := best
		candidate.Refusal = weight
		loss, err := heldOutLoss(taps, cv, width, candidate)
		if err != nil {
			return choice{}, err
		}
		if loss < bestLoss {
			best, bestLoss = candidate, loss
		}
	}
	return best, nil
}

func heldOutLoss(taps []tap, cv folding, width int, c choice) (float64, error) {
	conditions := map[string]*tally{}
	for held := range cv.k {
		train, test := splitTaps(cv, taps, held)
		theta, err := fitVotes(weigh(train, c.Drop, c.Refusal), width, c.Lambda)
		if err != nil {
			return 0, err
		}
		addConditionLoss(conditions, test, theta)
	}
	total := 0.0
	for _, tl := range conditions {
		total += tl.sum / float64(tl.count)
	}
	return total / float64(max(len(conditions), 1)), nil
}

func addConditionLoss(conditions map[string]*tally, taps []tap, theta []float64) {
	for _, t := range taps {
		if t.refusal {
			continue
		}
		for i := range t.slates {
			s := &t.slates[i]
			if s.dropped > 1 {
				continue
			}
			tl := conditions[s.lost]
			if tl == nil {
				tl = &tally{}
				conditions[s.lost] = tl
			}
			tl.sum += listLoss(s, theta)
			tl.count++
		}
	}
}
