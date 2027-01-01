package artist_test

import (
	"altune/api/search/internal/core"
	albumcore "altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/store"
	"errors"
	"testing"
)

func albumID(t *testing.T, text string) albumcore.ID {
	t.Helper()
	id, err := albumcore.NewID(text)
	if err != nil {
		t.Fatalf("NewID(%q): %v", text, err)
	}
	return id
}

func hit(t *testing.T, id, title string, release core.RecordType, year int, artists ...string) artist.AlbumHit {
	t.Helper()
	return artist.AlbumHit{
		ID: albumID(t, id), URL: "https://music.youtube.com/browse/" + id, Title: title, Artists: artists, Release: release,
		Year: year, Image: "https://lh3.googleusercontent.com/" + id, Explicit: true,
	}
}

func harderThanEver() store.AppearanceCandidate {
	return store.AppearanceCandidate{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum}
}

func TestDecideAppearance_TheOneAlbumWithTheSameTitleLeadAndTypeIsLinked(t *testing.T) {
	right := hit(t, "MPREb_harderEver1", "Harder Than Ever", core.RecordTypeAlbum, 2018, "Lil Baby")
	hits := []artist.AlbumHit{
		hit(t, "MPREb_streetGosp1", "Street Gossip", core.RecordTypeAlbum, 2018, "Lil Baby"),
		right,
		hit(t, "MPREb_harderEver2", "Harder Than Ever", core.RecordTypeAlbum, 2019, "Someone Else"),
	}

	got := artist.DecideAppearance(harderThanEver(), hits)

	if got.Outcome() != artist.AppearanceLinked || got.Album().ID != right.ID || got.Album().Year != 2018 {
		t.Errorf("DecideAppearance = %+v, want linked to MPREb_harderEver1", got)
	}
}

func TestDecideAppearance_TheTitleAndLeadAreComparedPlainAndFolded(t *testing.T) {
	hits := []artist.AlbumHit{hit(t, "MPREb_harderEver1", "Harder Than Ever (Explicit)", core.RecordTypeAlbum, 2018, "LIL BABY", "Drake")}

	if got := artist.DecideAppearance(harderThanEver(), hits); got.Outcome() != artist.AppearanceLinked {
		t.Errorf("DecideAppearance = %+v, want linked", got)
	}
}

func TestDecideAppearance_ALeadOfSeveralArtistsLinksTheAlbumWhoseArtistLineNamesThemAll(t *testing.T) {
	cases := map[string]struct {
		lead    string
		artists []string
	}{
		"two":   {"N.E.R.D & Rihanna", []string{"N.E.R.D", "Rihanna"}},
		"three": {"21 Savage, Offset & Metro Boomin", []string{"21 Savage", "Offset", "Metro Boomin"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			candidate := store.AppearanceCandidate{Collection: "1358772949", Title: "Without Warning", Lead: c.lead, Release: core.RecordTypeAlbum}
			hits := []artist.AlbumHit{hit(t, "MPREb_tL52sjnpJ76", "Without Warning", core.RecordTypeAlbum, 2017, c.artists...)}

			if got := artist.DecideAppearance(candidate, hits); got.Outcome() != artist.AppearanceLinked {
				t.Errorf("DecideAppearance = %+v, want linked", got)
			}
		})
	}
}

func TestDecideAppearance_ALeadOfSeveralArtistsDoesNotLinkAnAlbumOfOnlyOneOfThem(t *testing.T) {
	candidate := store.AppearanceCandidate{Collection: "1358772949", Title: "Without Warning", Lead: "21 Savage, Offset & Metro Boomin", Release: core.RecordTypeAlbum}
	hits := []artist.AlbumHit{hit(t, "MPREb_tL52sjnpJ76", "Without Warning", core.RecordTypeAlbum, 2017, "Offset")}

	if got := artist.DecideAppearance(candidate, hits); got.Outcome() != artist.AppearanceNone {
		t.Errorf("DecideAppearance = %+v, want none", got)
	}
}

func TestNewAppearanceLink_AFailedSearchHoldsNoAlbum(t *testing.T) {
	got, err := artist.NewAppearanceLink(artist.AppearanceFailed, artist.AlbumHit{})
	if err != nil || got.Outcome() != artist.AppearanceFailed {
		t.Errorf("NewAppearanceLink = %+v, %v; want a failed link", got, err)
	}
	right := hit(t, "MPREb_harderEver1", "Harder Than Ever", core.RecordTypeAlbum, 2018, "Lil Baby")
	if _, err := artist.NewAppearanceLink(artist.AppearanceFailed, right); !errors.Is(err, artist.ErrAlbumWithoutLink) {
		t.Errorf("NewAppearanceLink = %v, want %v", err, artist.ErrAlbumWithoutLink)
	}
}

func TestDecideAppearance_TwoAlbumsThatBothMatchAreAmbiguous(t *testing.T) {
	hits := []artist.AlbumHit{
		hit(t, "MPREb_harderEver1", "Harder Than Ever", core.RecordTypeAlbum, 2018, "Lil Baby"),
		hit(t, "MPREb_harderEver2", "Harder Than Ever", core.RecordTypeAlbum, 2018, "Lil Baby"),
	}

	if got := artist.DecideAppearance(harderThanEver(), hits); got.Outcome() != artist.AppearanceAmbiguous || got.Album().ID != (albumcore.ID{}) {
		t.Errorf("DecideAppearance = %+v, want ambiguous with no album", got)
	}
}

func TestDecideAppearance_TheSameAlbumListedTwiceIsLinkedOnce(t *testing.T) {
	once := hit(t, "MPREb_harderEver1", "Harder Than Ever", core.RecordTypeAlbum, 2018, "Lil Baby")

	if got := artist.DecideAppearance(harderThanEver(), []artist.AlbumHit{once, once}); got.Outcome() != artist.AppearanceLinked {
		t.Errorf("DecideAppearance = %+v, want linked", got)
	}
}

func TestDecideAppearance_ASingleOfTheSameTitleIsNotTheAlbum(t *testing.T) {
	hits := []artist.AlbumHit{hit(t, "MPREb_harderEver1", "Harder Than Ever", core.RecordTypeSingle, 2018, "Lil Baby")}

	if got := artist.DecideAppearance(harderThanEver(), hits); got.Outcome() != artist.AppearanceNone {
		t.Errorf("DecideAppearance = %+v, want none", got)
	}
}

func TestDecideAppearance_AnEPLinksToAnAlbumOrEPOfTheSameTitle(t *testing.T) {
	ep := store.AppearanceCandidate{Collection: "399911435", Title: "Deuces Remix", Lead: "Chris Brown", Release: core.RecordTypeEP}
	hits := []artist.AlbumHit{hit(t, "MPREb_deucesRemx1", "Deuces Remix", core.RecordTypeAlbum, 2010, "Chris Brown")}

	if got := artist.DecideAppearance(ep, hits); got.Outcome() != artist.AppearanceLinked {
		t.Errorf("DecideAppearance = %+v, want linked", got)
	}
}

func TestDecideAppearance_NoMatchingAlbumIsNone(t *testing.T) {
	if got := artist.DecideAppearance(harderThanEver(), nil); got.Outcome() != artist.AppearanceNone {
		t.Errorf("DecideAppearance = %+v, want none", got)
	}
}

func TestNewAppearanceLink_ALinkNeedsAnAlbumAndOnlyALinkHoldsOne(t *testing.T) {
	right := hit(t, "MPREb_harderEver1", "Harder Than Ever", core.RecordTypeAlbum, 2018, "Lil Baby")
	cases := map[string]struct {
		outcome artist.AppearanceOutcome
		hit     artist.AlbumHit
		want    error
	}{
		"linked without an album": {artist.AppearanceLinked, artist.AlbumHit{Title: "Harder Than Ever"}, artist.ErrLinkedWithoutAlbum},
		"none with an album":      {artist.AppearanceNone, right, artist.ErrAlbumWithoutLink},
		"pending with an album":   {artist.AppearancePending, right, artist.ErrAlbumWithoutLink},
		"an unknown outcome":      {artist.AppearanceOutcome(9), artist.AlbumHit{}, artist.ErrUnknownAppearance},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := artist.NewAppearanceLink(c.outcome, c.hit); !errors.Is(err, c.want) {
				t.Errorf("NewAppearanceLink = %v, want %v", err, c.want)
			}
		})
	}
	got, err := artist.NewAppearanceLink(artist.AppearanceLinked, right)
	if err != nil || got.Outcome() != artist.AppearanceLinked || got.Album().Title != "Harder Than Ever" {
		t.Errorf("NewAppearanceLink = %+v, %v; want linked to the album", got, err)
	}
}

func TestQueryOf_SearchesTheAlbumTitleThenItsLead(t *testing.T) {
	if got := artist.QueryOf(harderThanEver()); got != "Harder Than Ever Lil Baby" {
		t.Errorf("QueryOf = %q, want the title then the lead", got)
	}
}
