package find_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"slices"
	"testing"
)

func ranked(t *testing.T, typed string, items ...find.Item) []string {
	t.Helper()
	answer := find.Answer{Query: mustQuery(t, typed), Items: items}
	results := find.Rank(find.Join(answer)).Results
	titles := make([]string, len(results))
	for i, result := range results {
		titles[i] = result.Title
	}
	return titles
}

func TestRank_AResultWhoseTitleAndArtistAreTheWholeQueryComesBeforeOneThatOnlyHoldsItsWords(t *testing.T) {
	got := ranked(t, "halo beyonce", track("a", "Halo Theme", "Beyoncé", 100), track("b", "Halo", "Beyoncé", 261))

	if want := []string{"Halo", "Halo Theme"}; !slices.Equal(got, want) {
		t.Errorf("Rank = %v, want %v", got, want)
	}
}

func TestRank_AResultWithoutEveryTypedWordIsDroppedWhenOthersHaveThemAll(t *testing.T) {
	got := ranked(t, "halo", track("a", "Crazy in Love", "Beyoncé", 236), track("b", "Halo", "Beyoncé", 261))

	if want := []string{"Halo"}; !slices.Equal(got, want) {
		t.Errorf("Rank = %v, want %v", got, want)
	}
}

func TestRank_WhenNoResultHoldsEveryTypedWordAllAreKeptInYouTubesOrder(t *testing.T) {
	got := ranked(t, "beyonse halo", track("a", "Halo", "Beyoncé", 261), track("b", "Halo (Live)", "Beyoncé", 280))

	if want := []string{"Halo", "Halo (Live)"}; !slices.Equal(got, want) {
		t.Errorf("Rank = %v, want %v", got, want)
	}
}

func TestRank_WithinOneMatchYouTubesOrderOfEachKindDecides(t *testing.T) {
	got := ranked(t, "sombr", track("a", "undressed", "sombr", 180), track("b", "back to friends", "sombr", 200))

	if want := []string{"undressed", "back to friends"}; !slices.Equal(got, want) {
		t.Errorf("Rank = %v, want %v", got, want)
	}
}

func TestRank_ResultsOfEqualMatchAndPlaceGoArtistThenTrackThenAlbum(t *testing.T) {
	got := ranked(t, "sombr",
		album("lp", "I Barely Know Her", "sombr", core.RecordTypeAlbum),
		track("song", "back to friends", "sombr", 200),
		artist("UC", "sombr"))

	if want := []string{"sombr", "back to friends", "I Barely Know Her"}; !slices.Equal(got, want) {
		t.Errorf("Rank = %v, want %v", got, want)
	}
}

func TestRank_TheFirstAlbumComesBeforeTheSecondTrack(t *testing.T) {
	got := ranked(t, "sombr",
		track("one", "back to friends", "sombr", 200),
		track("two", "undressed", "sombr", 180),
		album("lp", "I Barely Know Her", "sombr", core.RecordTypeAlbum))

	if want := []string{"back to friends", "I Barely Know Her", "undressed"}; !slices.Equal(got, want) {
		t.Errorf("Rank = %v, want %v", got, want)
	}
}
