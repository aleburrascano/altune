package unreleased_test

import (
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/music"
	"errors"
	"slices"
	"testing"
)

func TestNewLimit_TakesAWholeNumberFromOneToAThousand(t *testing.T) {
	for _, n := range []int{1, 20, 1000} {
		if _, err := unreleased.NewLimit(n); err != nil {
			t.Errorf("NewLimit(%d) = %v, want a limit", n, err)
		}
	}
	for _, n := range []int{-1, 0, 1001} {
		if _, err := unreleased.NewLimit(n); !errors.Is(err, unreleased.ErrLimitOutOfRange) {
			t.Errorf("NewLimit(%d) = %v, want out of range", n, err)
		}
	}
}

func TestViewOf_KeepsTheStoredOrderAndCountsTheSongsBeforeTheLimit(t *testing.T) {
	stored := []unreleased.Song{{Title: "Lift"}, {Title: "True Love Waits"}, {Title: "Big Boots"}}
	two, _ := unreleased.NewLimit(2)

	items, count := unreleased.ViewOf(stored, "", two)
	if want := []string{"Lift", "True Love Waits"}; !slices.Equal(titles(items), want) || count != 3 {
		t.Errorf("limit 2: ViewOf = %v, %d; want %v and 3", titles(items), count, want)
	}
	all, count := unreleased.ViewOf(stored, "", unreleased.AllSongs)
	if len(all) != 3 || count != 3 {
		t.Errorf("no limit: ViewOf = %v, %d; want all three", titles(all), count)
	}
}

func TestViewOf_FiltersByTheTitleIgnoringCaseAccentsAndPunctuation(t *testing.T) {
	stored := []unreleased.Song{{Title: "Café Racer"}, {Title: "Lift"}, {Title: "CAFE-RACER (V2)"}, {Title: "Racer Café"}}
	one, _ := unreleased.NewLimit(1)

	items, count := unreleased.ViewOf(stored, "  cafe racer ", one)

	if want := []string{"Café Racer"}; !slices.Equal(titles(items), want) || count != 2 {
		t.Errorf("ViewOf = %v, %d; want %v and a count of 2 matches", titles(items), count, want)
	}
}

func TestSearchKey_IsTheTitleInPlainWords(t *testing.T) {
	if got, want := unreleased.SearchKey("Café-Racer (V2)"), music.NormalizeWords("Café-Racer (V2)"); got != want || got == "" {
		t.Errorf("SearchKey = %q, want %q", got, want)
	}
}

func TestSearchQuery_AsksForTwoLettersAtLeast(t *testing.T) {
	if _, ok := unreleased.SearchQuery(" L "); ok {
		t.Error("SearchQuery(one letter) is asked, want too short")
	}
	if query, ok := unreleased.SearchQuery("LI"); !ok || query != "li" {
		t.Errorf("SearchQuery(two letters) = %q, %v; want li asked", query, ok)
	}
}

func TestOwnershipKey_IsTheBestVersionTitleAndTheArtist(t *testing.T) {
	song := unreleased.Song{Title: "Lift", Versions: []unreleased.Version{{Title: "Lift [V1]", Quality: "Low Quality"}, {Title: "Lift [V2]", Quality: "CD Quality"}}}

	if got, want := unreleased.OwnershipKey(song, "Radiohead"), music.TrackIdentityKey("Lift [V2]", "Radiohead"); got != want {
		t.Errorf("OwnershipKey = %q, want %q", got, want)
	}
}
