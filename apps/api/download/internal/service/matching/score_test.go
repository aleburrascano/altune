package matching_test

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/matching"
	"math"
	"testing"
)

const (
	channelWeight  = 0.45
	lengthWeight   = 0.25
	categoryWeight = 0.20
	viewsWeight    = 0.10

	otherChannel   = 0.3
	unknownLength  = 0.5
	noMusic        = 0.2
	unknownViews   = 0.5
	rankPrecision  = 0.001
	scorePrecision = 0.01
)

func metadataRank(t *testing.T, track matching.RankTrack, c domain.AudioCandidate) float64 {
	t.Helper()
	return number(t, evaluation(t, track, c), "metadata_rank")
}

func near(got, want, precision float64) bool {
	return math.Abs(got-want) <= precision
}
