package core

import "strconv"

const numBucketBounds = 11

func BucketBoundsMs() [numBucketBounds]int64 {
	return [numBucketBounds]int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}
}

const numBuckets = numBucketBounds + 1

func bucketIndex(ms int64) int {
	for i, bound := range BucketBoundsMs() {
		if ms <= bound {
			return i
		}
	}
	return numBucketBounds
}

func BucketLabel(i int) string {
	if i >= numBucketBounds {
		return "+Inf"
	}
	return strconv.FormatInt(BucketBoundsMs()[i], 10)
}

func bucketOfLabel(label string) int {
	for i := range numBucketBounds {
		if BucketLabel(i) == label {
			return i
		}
	}
	return numBucketBounds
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

func classOf(status int) StatusClass {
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
