package service

import "math"

func TotalDropped(streamDrops, evicted int) int {
	if streamDrops > math.MaxInt-evicted {
		return math.MaxInt
	}
	return evicted + streamDrops
}
