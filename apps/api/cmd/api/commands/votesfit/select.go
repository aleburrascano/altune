package votesfit

import (
	"fmt"
	"hash/fnv"
	"slices"
	"sort"
)

type Options struct {
	Folds      int
	InnerFolds int
	Lambdas    []float64
	Drops      []float64
	Floors     Floors
	Accepted   []string
}

func DefaultOptions() Options {
	return Options{
		Folds:      5,
		InnerFolds: 3,
		Lambdas:    []float64{1e-4, 1e-3, 1e-2, 1e-1, 1},
		Drops:      []float64{0, 0.1, 0.2, 0.3, 0.4, 0.5},
	}
}

func (o Options) validate() error {
	if o.Folds < 2 || o.InnerFolds < 2 || len(o.Lambdas) == 0 || len(o.Drops) == 0 {
		return fmt.Errorf("%w: folds need at least 2, and lambdas and drop probabilities at least one value", ErrOptions)
	}
	for _, d := range o.Drops {
		if d < 0 || d >= 1 {
			return fmt.Errorf("%w: a drop probability is at least 0 and below 1, got %v", ErrOptions, d)
		}
	}
	return nil
}

type folding struct {
	of map[string]int
	k  int
}

func foldGroups(taps []tap, k int) folding {
	unique := make([]string, 0, len(taps))
	for _, t := range taps {
		unique = append(unique, t.group)
	}
	slices.Sort(unique)
	unique = slices.Compact(unique)
	sort.Slice(unique, func(i, j int) bool {
		hi, hj := groupHash(unique[i]), groupHash(unique[j])
		if hi != hj {
			return hi < hj
		}
		return unique[i] < unique[j]
	})
	of := make(map[string]int, len(unique))
	for i, g := range unique {
		of[g] = i % k
	}
	return folding{of: of, k: k}
}

func groupHash(group string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(group))
	return h.Sum64()
}

func (f folding) split(taps []tap, held int) (train, test []tap) {
	for _, t := range taps {
		side := &train
		if f.of[t.group] == held {
			side = &test
		}
		*side = append(*side, t)
	}
	return train, test
}

type choice struct {
	Lambda float64
	Drop   float64
}

type tally struct {
	sum   float64
	count int
}

func choose(taps []tap, opt Options, folds, width int) (choice, error) {
	cv := foldGroups(taps, folds)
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
	return best, nil
}

func heldOutLoss(taps []tap, cv folding, width int, c choice) (float64, error) {
	conditions := map[string]*tally{}
	for held := range cv.k {
		train, test := cv.split(taps, held)
		theta, err := fit(weigh(train, c.Drop), width, c.Lambda)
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
