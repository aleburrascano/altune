package core

import "strconv"

const NumBucketBounds = 11

func BucketBoundsMs() [NumBucketBounds]int64 {
	return [NumBucketBounds]int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}
}

const NumBuckets = NumBucketBounds + 1

func BucketIndex(ms int64) int {
	for i, bound := range BucketBoundsMs() {
		if ms <= bound {
			return i
		}
	}
	return NumBucketBounds
}

func BucketLabel(i int) string {
	if i >= NumBucketBounds {
		return "+Inf"
	}
	return strconv.FormatInt(BucketBoundsMs()[i], 10)
}

func BucketOfLabel(label string) int {
	for i := range NumBucketBounds {
		if BucketLabel(i) == label {
			return i
		}
	}
	return NumBucketBounds
}

type StatusClass int

const (
	Class2xx StatusClass = iota
	Class4xx
	Class5xx
	NumStatusClasses
	NoClass StatusClass = -1
)

const (
	statusClassDivisor = 100
	statusClassOK      = 2
	statusClassClient  = 4
	statusClassServer  = 5
)

func ClassOf(status int) StatusClass {
	switch status / statusClassDivisor {
	case statusClassOK:
		return Class2xx
	case statusClassClient:
		return Class4xx
	case statusClassServer:
		return Class5xx
	default:
		return NoClass
	}
}
