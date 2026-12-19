package core_test

import (
	"altune/api/search/internal/core"
	"errors"
	"math"
	"slices"
	"testing"
)

func column(t *testing.T, name string) int {
	t.Helper()
	i := slices.Index(core.VoteFeatureNames(), name)
	if i < 0 {
		t.Fatalf("no feature %q in %v", name, core.VoteFeatureNames())
	}
	return i
}

func TestFillVoteFeatures_ARankedProviderVotesOneOverOnePlusItsBestRank(t *testing.T) {
	row := make([]float64, core.VoteFeatureCount())

	core.FillVoteFeatures(row, core.VoteInputs{
		BestRank: map[core.Provider]int{core.ProviderDeezer: 0, core.ProviderSpotify: 3},
	})

	if got := row[column(t, "rank:deezer")]; got != 1 {
		t.Errorf("deezer at rank 0 = %v, want 1", got)
	}
	if got := row[column(t, "rank:spotify")]; got != 0.25 {
		t.Errorf("spotify at rank 3 = %v, want 0.25", got)
	}
	if got := row[column(t, "rank:youtube")]; got != 0 {
		t.Errorf("an absent provider = %v, want 0", got)
	}
}

func TestFillVoteFeatures_CarriesTopPickRelevanceAndTailAndClearsOldValues(t *testing.T) {
	row := make([]float64, core.VoteFeatureCount())
	for i := range row {
		row[i] = 9
	}

	core.FillVoteFeatures(row, core.VoteInputs{TopPick: true, Relevance: 0.5, LowConfidenceTail: true})

	for name, want := range map[string]float64{"top_pick": 1, "relevance": 0.5, "low_confidence_tail": 1, "rank:deezer": 0} {
		if got := row[column(t, name)]; got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	core.FillVoteFeatures(row, core.VoteInputs{})
	if got := row[column(t, "top_pick")]; got != 0 {
		t.Errorf("top_pick after an empty fill = %v, want 0", got)
	}
}

func TestVotesScore_IsTheWeightedSumOfTheRow(t *testing.T) {
	weights := make([]float64, core.VoteFeatureCount())
	weights[column(t, "rank:deezer")] = 2
	weights[column(t, "relevance")] = 3
	votes, err := core.NewVotes(core.VoteFeatureNames(), weights)
	if err != nil {
		t.Fatal(err)
	}
	row := make([]float64, len(weights))
	core.FillVoteFeatures(row, core.VoteInputs{BestRank: map[core.Provider]int{core.ProviderDeezer: 1}, Relevance: 0.5})

	if got, want := votes.Score(row), 2*0.5+3*0.5; got != want {
		t.Errorf("Score = %v, want %v", got, want)
	}
}

func TestVotesScore_WithoutAProviderTheRestStillRank(t *testing.T) {
	weights := make([]float64, core.VoteFeatureCount())
	weights[column(t, "rank:deezer")] = 2
	weights[column(t, "rank:spotify")] = 1
	votes, err := core.NewVotes(core.VoteFeatureNames(), weights)
	if err != nil {
		t.Fatal(err)
	}
	score := func(ranks map[core.Provider]int) float64 {
		row := make([]float64, len(weights))
		core.FillVoteFeatures(row, core.VoteInputs{BestRank: ranks})
		return votes.Score(row)
	}

	first := score(map[core.Provider]int{core.ProviderSpotify: 0})
	second := score(map[core.Provider]int{core.ProviderSpotify: 4})

	if first <= second || math.IsNaN(first) {
		t.Errorf("with deezer gone, spotify's first (%v) must outscore its fifth (%v)", first, second)
	}
}

func TestNewVotes_RefusesAFeatureListOrShapeThatDoesNotMatchTheCode(t *testing.T) {
	names := core.VoteFeatureNames()
	good := make([]float64, len(names))
	renamed := slices.Clone(names)
	renamed[0] = "rank:nowhere"
	nan := slices.Clone(good)
	nan[0] = math.NaN()

	tests := []struct {
		name     string
		features []string
		weights  []float64
		want     error
	}{
		{"a renamed feature", renamed, good, core.ErrVotesFeatures},
		{"a missing feature", names[1:], good, core.ErrVotesFeatures},
		{"too few weights", names, good[1:], core.ErrVotesShape},
		{"a weight that is not a number", names, nan, core.ErrVotesShape},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := core.NewVotes(tt.features, tt.weights); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestVotes_TheZeroValueIsNotReady(t *testing.T) {
	if (core.Votes{}).Ready() {
		t.Error("a zero Votes reports ready")
	}
}
