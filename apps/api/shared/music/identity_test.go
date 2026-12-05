package music_test

import (
	"altune/api/shared/music"
	"testing"
)

func TestTrackIdentityKey_FoldsTitleAndArtistSpellings(t *testing.T) {
	if music.TrackIdentityKey("Alive", "Pearl Jam") != music.TrackIdentityKey("alive", "PEARL JAM") {
		t.Fatal("case-only spellings of one title and artist must share a key")
	}
	if music.TrackIdentityKey("Alive", "Pearl Jam") == music.TrackIdentityKey("Black", "Pearl Jam") {
		t.Fatal("different titles must not share a key")
	}
}

func TestTrackIdentityKey_ClientSpellingPairsShareAKey(t *testing.T) {
	pairs := []struct{ titleA, artistA, titleB, artistB string }{
		{"Don't Stop", "Fleetwood Mac", "Dont Stop", "Fleetwood Mac"},
		{"Song (Remastered 2011)", "X", "Song", "X"},
		{"Halo", "Beyoncé", "Halo", "Beyonce"},
		{"Love & Theft", "X", "Love and Theft", "X"},
	}
	for _, p := range pairs {
		if music.TrackIdentityKey(p.titleA, p.artistA) != music.TrackIdentityKey(p.titleB, p.artistB) {
			t.Errorf("(%q, %q) and (%q, %q) must share a key", p.titleA, p.artistA, p.titleB, p.artistB)
		}
	}
}

func TestTrackIdentityKey_DecorationKeepsTheSongAndVersionsSplitIt(t *testing.T) {
	same := []string{
		"Song (Remastered 2011)", "Song [Deluxe Edition]", "Song (Explicit)",
		"Song (Radio Edit)", "Song - Remastered 2011", "Song - Radio Edit", "Song (Single Version)",
		"Song (Album Version)",
	}
	for _, title := range same {
		if music.TrackIdentityKey(title, "X") != music.TrackIdentityKey("Song", "X") {
			t.Errorf("%q must share a key with the plain title", title)
		}
	}
	different := []string{
		"Song (Live)", "Song (Live at Wembley)", "Song - Remix", "Song (Acoustic)", "Song (Slowed)",
		"Song (A Cappella)", "Song [Instrumental]", "Song - Live", "Song (Sped Up)",
		"Song - Part 2", "Song - II. Adagio", "Song (Pt. 2)", "Song (Interlude)",
		"Song - Clean Bandit Remix", "Song (Explicit Remix)", "Song - feat. Y - Live",
		"Song (feat. Y)", "Song - feat. Y", "Song (feat. Y Remix)", "Song (feat. Y Acoustic)",
		"Song (feat. Y Live Version)", "Song - feat. Y Live",
		"Song (Piano Version)", "Song (Spanish Version)", "Song (With Orchestra)", "Song (with Y)",
	}
	for _, title := range different {
		if music.TrackIdentityKey(title, "X") == music.TrackIdentityKey("Song", "X") {
			t.Errorf("%q must not share a key with the plain title", title)
		}
	}
	if music.TrackIdentityKey("Song (Live)", "X") == music.TrackIdentityKey("Song (Remix)", "X") {
		t.Error("live and remix versions must not share a key")
	}
}
