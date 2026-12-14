package matchertrain

import (
	"hash/fnv"
	"slices"
	"sort"
)

type folding struct {
	of map[string]int
	k  int
}

func foldGroups(groups []string, k int) folding {
	unique := slices.Clone(groups)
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

func (f folding) split(rows []sample, held int) (train, test []sample) {
	for _, r := range rows {
		side := &train
		if f.of[r.group] == held {
			side = &test
		}
		*side = append(*side, r)
	}
	return train, test
}

func groupsOf(rows []sample) []string {
	groups := make([]string, len(rows))
	for i, r := range rows {
		groups[i] = r.group
	}
	return groups
}

func chooseLambda(rows []sample, grid []float64, folds int) (float64, error) {
	cv := foldGroups(groupsOf(rows), folds)
	best, bestLoss := grid[0], 0.0
	for gi, lambda := range grid {
		loss := 0.0
		for held := range folds {
			train, test := cv.split(rows, held)
			m, err := fit(train, lambda)
			if err != nil {
				return 0, err
			}
			ys, ps := labelsAndScores(test, m)
			loss += logLoss(ys, ps) * float64(len(test))
		}
		if gi == 0 || loss < bestLoss {
			best, bestLoss = lambda, loss
		}
	}
	return best, nil
}

func labelsAndScores(rows []sample, m fitted) (ys, ps []float64) {
	ys = make([]float64, len(rows))
	ps = make([]float64, len(rows))
	for i, r := range rows {
		ys[i], ps[i] = r.y, m.probability(r.x)
	}
	return ys, ps
}
