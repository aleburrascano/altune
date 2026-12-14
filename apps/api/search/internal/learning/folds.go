package learning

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

func splitFold[T any](f folding, rows []T, group func(T) string, held int) (train, test []T) {
	for _, r := range rows {
		side := &train
		if f.of[group(r)] == held {
			side = &test
		}
		*side = append(*side, r)
	}
	return train, test
}
