package shell

import (
	"sort"
	"strconv"
)

var bucketUpperBoundsMs = []int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}

func bucketIndex(ms int64) int {
	return sort.Search(len(bucketUpperBoundsMs), func(i int) bool { return ms <= bucketUpperBoundsMs[i] })
}

func bucketLabel(i int) string {
	if i >= len(bucketUpperBoundsMs) {
		return "+Inf"
	}
	return strconv.FormatInt(bucketUpperBoundsMs[i], 10)
}

func bucketOfLabel(label string) int {
	for i := range bucketUpperBoundsMs {
		if bucketLabel(i) == label {
			return i
		}
	}
	return len(bucketUpperBoundsMs)
}

const (
	class2xx = iota
	class4xx
	class5xx
	numStatusClasses
)

const (
	statusClassDivisor = 100
	statusClassOK      = 2
	statusClassClient  = 4
	statusClassServer  = 5
)

func statusClassIndex(status int) int {
	switch status / statusClassDivisor {
	case statusClassOK:
		return class2xx
	case statusClassClient:
		return class4xx
	case statusClassServer:
		return class5xx
	default:
		return -1
	}
}
