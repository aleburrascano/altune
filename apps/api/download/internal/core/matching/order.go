package matching

import (
	"altune/api/download/internal/core"
	"cmp"
	"slices"
	"strings"
)

func appendSorted(ranked []core.AudioCandidate, bucket []entry, compare func(a, b entry) int) []core.AudioCandidate {
	slices.SortStableFunc(bucket, compare)
	for _, e := range bucket {
		ranked = append(ranked, e.candidate)
	}
	return ranked
}

func compareResolved(a, b entry) int {
	return cmp.Or(
		trueFirst(isUsersPick(a), isUsersPick(b)),
		trueFirst(a.explicitFits, b.explicitFits),
		compareTie(a, b),
	)
}

func compareOfficial(a, b entry) int {
	return cmp.Or(
		falseFirst(a.isOtherVersion, b.isOtherVersion),
		trueFirst(a.artistMatch, b.artistMatch),
		trueFirst(a.featMatch, b.featMatch),
		cmp.Compare(a.qualDistance, b.qualDistance),
		cmp.Compare(b.identityScore, a.identityScore),
		compareTie(a, b),
	)
}

func compareOther(a, b entry) int {
	return cmp.Or(
		falseFirst(a.isOtherVersion, b.isOtherVersion),
		cmp.Compare(b.identityScore, a.identityScore),
		trueFirst(a.featMatch, b.featMatch),
		cmp.Compare(b.metadataRank, a.metadataRank),
		cmp.Compare(a.qualDistance, b.qualDistance),
		compareTie(a, b),
	)
}

func compareTie(a, b entry) int {
	return cmp.Or(
		cmp.Compare(a.durationDelta, b.durationDelta),
		strings.Compare(a.candidate.URL, b.candidate.URL),
	)
}

func isUsersPick(e entry) bool {
	return e.candidate.Kind == core.KindCatalogPin
}

func trueFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

func falseFirst(a, b bool) int {
	return trueFirst(b, a)
}
