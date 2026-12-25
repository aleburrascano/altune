package catalog_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/store"
	"slices"
	"testing"
)

func TestReleaseTypeOf_ACompilationWinsThenThePrimaryTypeIgnoringCase(t *testing.T) {
	cases := []struct {
		primary   string
		secondary []string
		want      core.RecordType
	}{
		{"Album", []string{"Compilation"}, core.RecordTypeCompilation},
		{"Album", []string{"Live"}, core.RecordTypeAlbum},
		{"album", nil, core.RecordTypeAlbum},
		{"EP", nil, core.RecordTypeEP},
		{"Single", []string{"Remix"}, core.RecordTypeSingle},
		{"Broadcast", nil, core.RecordTypeUnknown},
		{"", nil, core.RecordTypeUnknown},
	}
	for _, c := range cases {
		if got := catalog.ReleaseTypeOf(c.primary, c.secondary); got != c.want {
			t.Errorf("ReleaseTypeOf(%q, %v) = %q, want %q", c.primary, c.secondary, got, c.want)
		}
	}
}

func TestLiveOf_IsTrueWhenLiveIsASecondaryType(t *testing.T) {
	if !catalog.LiveOf([]string{"Compilation", "live"}) || catalog.LiveOf([]string{"Compilation"}) || catalog.LiveOf(nil) {
		t.Error("LiveOf wants true only when Live is among the secondary types")
	}
}

func TestGenresOf_KeepsGenreTagsByVotesThenName(t *testing.T) {
	got := catalog.GenresOf([]store.Tag{
		{Name: "rock", Votes: 3, Genre: true},
		{Name: "french", Votes: 9},
		{Name: "electronic", Votes: 9, Genre: true},
		{Name: "house", Votes: 3, Genre: true},
	})

	if want := []string{"electronic", "house", "rock"}; !slices.Equal(got, want) {
		t.Errorf("GenresOf = %v, want %v", got, want)
	}
}

func TestRatingOf_MapsMusicBrainzsHundredScaleOntoFiveStars(t *testing.T) {
	if got := catalog.RatingOf(catalog.Rating{Value: 85, Votes: 12, Known: true}); got != (store.Rating{Value: 4.25, Votes: 12, Known: true}) {
		t.Errorf("RatingOf(85 of 100) = %+v, want 4.25 stars from 12 votes", got)
	}
	if got := catalog.RatingOf(catalog.Rating{}); got != (store.Rating{}) {
		t.Errorf("RatingOf(no rating) = %+v, want no rating", got)
	}
}
