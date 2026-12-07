package music_test

import (
	"altune/api/shared/music"
	"encoding/json"
	"os"
	"testing"
)

type oldClientCase struct {
	TitleA        string `json:"title_a"`
	ArtistA       string `json:"artist_a"`
	TitleB        string `json:"title_b"`
	ArtistB       string `json:"artist_b"`
	OldClientSame bool   `json:"old_client_same"`
	Intent        string `json:"intent"`
}

func TestTrackIdentityKey_AgreesWithTheOldClientRuleExceptWhereItIsMeantToJoinMore(t *testing.T) {
	raw, err := os.ReadFile("testdata/identity_old_client_golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []oldClientCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(golden.Cases) == 0 {
		t.Fatal("golden file holds no cases")
	}
	for _, c := range golden.Cases {
		serverSame := music.TrackIdentityKey(c.TitleA, c.ArtistA) == music.TrackIdentityKey(c.TitleB, c.ArtistB)
		wantSame := c.OldClientSame || c.Intent == "joins"
		if serverSame != wantSame {
			t.Errorf("(%q, %q) vs (%q, %q): server joins = %v, want %v (old client joined = %v, intent %s)",
				c.TitleA, c.ArtistA, c.TitleB, c.ArtistB, serverSame, wantSame, c.OldClientSame, c.Intent)
		}
		if c.OldClientSame && !serverSame {
			t.Errorf("(%q, %q) vs (%q, %q): the old client joined them and the server splits them", c.TitleA, c.ArtistA, c.TitleB, c.ArtistB)
		}
	}
}

func TestAlbumAndArtistIdentityKeys_FoldSpellings(t *testing.T) {
	if music.ArtistIdentityKey("Beyoncé") != music.ArtistIdentityKey(" BEYONCE ") {
		t.Error("spellings of one artist must share a key")
	}
	if music.AlbumIdentityKey("Rumours", "Fleetwood Mac") != music.AlbumIdentityKey("rumours", "FLEETWOOD  MAC") {
		t.Error("spellings of one album must share a key")
	}
	if music.AlbumIdentityKey("Rumours", "Fleetwood Mac") == music.AlbumIdentityKey("Rumours", "Other") {
		t.Error("the same title by another artist must not share a key")
	}
}

func TestAlbumAndArtistIdentityKeys_KeepNamesMadeOfSymbols(t *testing.T) {
	for _, name := range []string{"÷", "+", "×", "!!!", "†††", "|", "!|!"} {
		if key := music.ArtistIdentityKey(name); key == "" {
			t.Errorf("ArtistIdentityKey(%q) is empty, so the artist could never find its tracks", name)
		}
		key := music.AlbumIdentityKey(name, "Ed Sheeran")
		if !music.AlbumKeyMatches(key, name, "", "Ed Sheeran") {
			t.Errorf("album %q does not match its own key %q", name, key)
		}
	}
	if music.ArtistIdentityKey("!!!") == music.ArtistIdentityKey("???") {
		t.Error("two different symbol-only names must not share a key")
	}
}

func TestAlbumKeyMatches(t *testing.T) {
	key := music.AlbumIdentityKey("Rumours", "Fleetwood Mac")
	cases := []struct {
		name                     string
		key                      string
		album, albumArtist, from string
		want                     bool
	}{
		{"same spelling", key, "Rumours", "Fleetwood Mac", "Fleetwood Mac", true},
		{"other case", key, "rumours", "fleetwood mac", "x", true},
		{"track artist stands in for a missing album artist", key, "Rumours", "", "Fleetwood Mac", true},
		{"album artist wins over the track artist", key, "Rumours", "Other", "Fleetwood Mac", false},
		{"other album", key, "Tusk", "Fleetwood Mac", "Fleetwood Mac", false},
		{"no artist wanted matches any artist", music.AlbumIdentityKey("Rumours", ""), "Rumours", "Anyone", "Anyone", true},
		{"no title never matches", music.AlbumIdentityKey("", "Fleetwood Mac"), "", "Fleetwood Mac", "Fleetwood Mac", false},
	}
	for _, c := range cases {
		if got := music.AlbumKeyMatches(c.key, c.album, c.albumArtist, c.from); got != c.want {
			t.Errorf("%s: AlbumKeyMatches = %v, want %v", c.name, got, c.want)
		}
	}
}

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
