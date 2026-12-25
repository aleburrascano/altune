package unreleased_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"slices"
	"testing"
	"time"
)

const carti unreleased.GeniusArtistID = 1031

func listed(id core.GeniusID, title string, lead unreleased.GeniusArtistID, featured ...unreleased.GeniusArtistID) unreleased.GeniusSong {
	return unreleased.GeniusSong{Song: unreleased.Song{Genius: id, Title: title}, Lead: lead, Featured: featured}
}

func titles(songs []unreleased.Song) []string {
	out := make([]string, len(songs))
	for i, s := range songs {
		out[i] = s.Title
	}
	return out
}

func TestCreditedSongs_KeepsTheArtistsOwnSongsAndTheOnesItIsFeaturedOnInOrder(t *testing.T) {
	got := unreleased.CreditedSongs([]unreleased.GeniusSong{
		listed(1, "Sky", carti),
		listed(2, "Hot Boy", 77, 12, carti),
		listed(3, "Someone Else's Song", 77, 12),
		listed(4, "Rockstar Made", carti, 12),
	}, carti)

	if want := []string{"Sky", "Hot Boy", "Rockstar Made"}; !slices.Equal(titles(got), want) {
		t.Errorf("CreditedSongs = %v, want %v", titles(got), want)
	}
}

func TestCreditedSongs_DropsTranslationPagesAndASongListedTwice(t *testing.T) {
	got := unreleased.CreditedSongs([]unreleased.GeniusSong{
		listed(1, "Sky", carti),
		listed(2, "Sky (Traducción al Español)", carti),
		listed(1, "Sky", carti),
		listed(3, "Sky (English Translation)", 77, carti),
	}, carti)

	if want := []string{"Sky"}; !slices.Equal(titles(got), want) {
		t.Errorf("CreditedSongs = %v, want %v", titles(got), want)
	}
}

func TestPauseOf_StopsUnderThreeThousandCallsLeftUntilTheWindowResets(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	until, paused := unreleased.PauseOf(unreleased.Budget{Remaining: 2999, ResetAt: now.Add(10 * time.Minute), Known: true}, now)
	if !paused || !until.Equal(now.Add(10*time.Minute)) {
		t.Errorf("2999 left: PauseOf = %v, %v; want paused until the reset, %v", until, paused, now.Add(10*time.Minute))
	}
	if _, paused := unreleased.PauseOf(unreleased.Budget{Remaining: 3000, ResetAt: now.Add(time.Hour), Known: true}, now); paused {
		t.Error("3000 left: want no pause, the floor itself may still be spent down to")
	}
	if _, paused := unreleased.PauseOf(unreleased.Budget{}, now); paused {
		t.Error("no headers seen yet: want no pause")
	}
}

func TestPauseOf_EndsOnceTheClockReachesTheReset(t *testing.T) {
	resetAt := time.Date(2026, 12, 24, 12, 10, 0, 0, time.UTC)
	spent := unreleased.Budget{Remaining: 120, ResetAt: resetAt, Known: true}

	if until, paused := unreleased.PauseOf(spent, resetAt.Add(-time.Second)); !paused || !until.Equal(resetAt) {
		t.Errorf("a second before the reset: PauseOf = %v, %v; want paused until %v", until, paused, resetAt)
	}
	for _, now := range []time.Time{resetAt, resetAt.Add(time.Hour)} {
		if _, paused := unreleased.PauseOf(spent, now); paused {
			t.Errorf("at %v: want no pause, the window has reset and the budget is unknown until Genius answers again", now)
		}
	}
}
