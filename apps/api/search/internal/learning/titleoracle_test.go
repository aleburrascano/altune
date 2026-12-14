package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/learning"
	"testing"
)

func track(title, artist string) search.SearchResult {
	return search.SearchResult{Kind: search.ResultKindTrack, Title: title, Subtitle: artist}
}

func TestKey_IgnoresPunctuationCaseAndFeaturedCreditsButKeepsVersionText(t *testing.T) {
	base := learning.OracleKey(track("Halo (Remix)", "Beyoncé"))
	for _, same := range []search.SearchResult{
		track("Halo - Remix", "BEYONCE"),
		track("halo [remix]", "Beyoncé feat. Someone"),
		track("Halo (Remix)", "Beyoncé, Someone"),
	} {
		if got := learning.OracleKey(same); got != base {
			t.Errorf("Key(%q, %q) = %q, want %q", same.Title, same.Subtitle, got, base)
		}
	}
	for _, different := range []search.SearchResult{
		track("Halo", "Beyoncé"),
		track("Halo (Remix)", "Someone Else"),
		{Kind: search.ResultKindAlbum, Title: "Halo (Remix)", Subtitle: "Beyoncé"},
	} {
		if got := learning.OracleKey(different); got == base {
			t.Errorf("Key(%q, %q) = %q, want it to differ", different.Title, different.Subtitle, got)
		}
	}
}

func TestKey_IsEmptyForAResultWithoutATitle(t *testing.T) {
	if got := learning.OracleKey(track("  ", "Beyoncé")); got != "" {
		t.Errorf("Key = %q, want empty", got)
	}
}
