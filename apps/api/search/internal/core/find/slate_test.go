package find_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"fmt"
	"testing"
)

func slateOf(t *testing.T, results ...find.Result) find.Slate {
	t.Helper()
	return find.NewSlate(find.Ranked{Query: mustQuery(t, "sombr"), Results: results})
}

func result(kind find.Kind, title string) find.Result {
	return find.Result{Kind: kind, Title: title, Sources: []core.ProviderLink{youtube(title)}}
}

func TestNewSlate_TheFirstResultIsOnTopAndTheRestFormOneSectionPerKindInTheOrderTheyFirstAppear(t *testing.T) {
	slate := slateOf(t,
		result(find.KindArtist, "sombr"),
		result(find.KindTrack, "back to friends"),
		result(find.KindAlbum, "I Barely Know Her"),
		result(find.KindTrack, "undressed"))

	if slate.Top == nil || slate.Top.Title != "sombr" {
		t.Fatalf("Top = %+v, want sombr", slate.Top)
	}
	if len(slate.Sections) != 2 {
		t.Fatalf("Sections = %d, want 2: tracks, then albums", len(slate.Sections))
	}
	tracks, albums := slate.Sections[0], slate.Sections[1]
	if tracks.Kind != find.KindTrack || len(tracks.Results) != 2 || tracks.Results[0].Title != "back to friends" || tracks.Results[1].Title != "undressed" || tracks.HasMore {
		t.Errorf("first section = %+v, want the two tracks in order and no more", tracks)
	}
	if albums.Kind != find.KindAlbum || len(albums.Results) != 1 || albums.Results[0].Title != "I Barely Know Her" || albums.HasMore {
		t.Errorf("second section = %+v, want the one album and no more", albums)
	}
}

func TestNewSlate_ASectionShowsTenAndSaysThereIsMore(t *testing.T) {
	results := []find.Result{result(find.KindArtist, "sombr")}
	for i := range 11 {
		results = append(results, result(find.KindTrack, fmt.Sprintf("song %d", i+1)))
	}

	slate := slateOf(t, results...)

	if len(slate.Sections) != 1 {
		t.Fatalf("Sections = %d, want 1", len(slate.Sections))
	}
	section := slate.Sections[0]
	if len(section.Results) != 10 || section.Results[9].Title != "song 10" || !section.HasMore {
		t.Errorf("section = %d results ending %q, has more %v; want songs 1 to 10 and more", len(section.Results), section.Results[len(section.Results)-1].Title, section.HasMore)
	}
}

func TestNewSlate_NothingFoundHasNoTopAndNoSection(t *testing.T) {
	slate := slateOf(t)

	if slate.Top != nil || len(slate.Sections) != 0 || slate.Query.Text() != "sombr" {
		t.Errorf("slate = query %q, top %+v, %d sections; want the query sombr, no top and no section", slate.Query.Text(), slate.Top, len(slate.Sections))
	}
}
