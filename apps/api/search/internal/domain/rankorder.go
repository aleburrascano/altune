package domain

import (
	"cmp"
	"strings"
)

type Key struct {
	Demoted   bool
	TopPick   bool
	Relevance float64
	RRF       float64
	Subtitle  string
	Title     string
}

func Less(a, b Key) bool {
	return compare(a, b) < 0
}

func compare(a, b Key) int {
	return cmp.Or(
		preferTrue(b.Demoted, a.Demoted),
		preferTrue(a.TopPick, b.TopPick),
		cmp.Compare(b.Relevance, a.Relevance),
		cmp.Compare(b.RRF, a.RRF),
		strings.Compare(a.Subtitle, b.Subtitle),
		strings.Compare(a.Title, b.Title),
	)
}

func preferTrue(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}
