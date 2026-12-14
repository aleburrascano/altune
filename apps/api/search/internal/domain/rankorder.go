package domain

import (
	"cmp"
	"strings"
)

type Key struct {
	Score    float64
	Subtitle string
	Title    string
}

func Less(a, b Key) bool {
	return compare(a, b) < 0
}

func compare(a, b Key) int {
	return cmp.Or(
		cmp.Compare(b.Score, a.Score),
		strings.Compare(a.Subtitle, b.Subtitle),
		strings.Compare(a.Title, b.Title),
	)
}
