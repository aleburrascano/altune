package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	"slices"
	"testing"
)

func TestCollapseArtistDuplicates(t *testing.T) {
	t.Run("groups same-name artists keeping highest popularity", func(t *testing.T) {
		results := []core.SearchResult{
			memory.ArtistResult(core.ProviderDeezer, "1", "Che", memory.WithPopularity(80),
				memory.WithExtras(core.Extras{Disambiguation: "Atlanta rapper"})),
			memory.TrackResult(core.ProviderDeezer, "t1", "BA$$", "Che"),
			memory.ArtistResult(core.ProviderDeezer, "2", "Che", memory.WithPopularity(30),
				memory.WithExtras(core.Extras{Disambiguation: "Korean singer-songwriter"})),
			memory.ArtistResult(core.ProviderDeezer, "3", "Che", memory.WithPopularity(10)),
		}
		got := shell.CollapseArtistDuplicates(results)

		if len(got) != 2 {
			t.Fatalf("expected 2 results (1 artist + 1 track), got %d", len(got))
		}
		if got[0].Title != "Che" || got[0].Kind != core.ResultKindArtist {
			t.Errorf("expected primary artist 'Che', got %q kind=%s", got[0].Title, got[0].Kind)
		}
		list := got[0].Extras.CollapsedArtists
		if len(list) == 0 {
			t.Fatal("expected collapsed_artists extra on primary artist")
		}
		if len(list) != 2 {
			t.Errorf("expected 2 collapsed artists, got %d", len(list))
		}
		if got[1].Kind != core.ResultKindTrack {
			t.Errorf("expected track result preserved, got kind=%s", got[1].Kind)
		}
	})
}

func TestCollapseArtistDuplicates_LeavesUniqueArtistsAlone(t *testing.T) {
	t.Run("no grouping when names differ", func(t *testing.T) {
		results := []core.SearchResult{
			memory.ArtistResult(core.ProviderDeezer, "1", "Drake", memory.WithPopularity(90)),
			memory.ArtistResult(core.ProviderDeezer, "2", "Aurora", memory.WithPopularity(70)),
		}
		got := shell.CollapseArtistDuplicates(results)
		if len(got) != 2 {
			t.Errorf("expected 2 distinct artists preserved, got %d", len(got))
		}
		if len(got[0].Extras.CollapsedArtists) != 0 {
			t.Error("unexpected collapsed_artists on unique-name artist")
		}
	})

	t.Run("single artist not collapsed", func(t *testing.T) {
		results := []core.SearchResult{
			memory.ArtistResult(core.ProviderDeezer, "1", "Che", memory.WithPopularity(80)),
		}
		got := shell.CollapseArtistDuplicates(results)
		if len(got) != 1 {
			t.Errorf("expected 1 result, got %d", len(got))
		}
		if len(got[0].Extras.CollapsedArtists) != 0 {
			t.Error("single artist should not have collapsed_artists")
		}
	})
}

func TestDropCollabArtistCards(t *testing.T) {
	yachty := memory.ArtistResult(core.ProviderDeezer, "1", "Lil Yachty", memory.WithFanCount(5_000_000))
	cochise := memory.ArtistResult(core.ProviderDeezer, "2", "Cochise", memory.WithFanCount(400_000))
	simon := memory.ArtistResult(core.ProviderDeezer, "3", "Simon", memory.WithFanCount(100))

	tests := []struct {
		name  string
		card  core.SearchResult
		with  []core.SearchResult
		keeps bool
	}{
		{"comma collab", memory.ArtistResult(core.ProviderDeezer, "10", "DDG, Lil Yachty"), []core.SearchResult{yachty}, false},
		{"x collab", memory.ArtistResult(core.ProviderDeezer, "11", "BIA x Lil Yachty", memory.WithFanCount(11)), []core.SearchResult{yachty}, false},
		{"ampersand collab", memory.ArtistResult(core.ProviderDeezer, "12", "Cochise & $NOT", memory.WithFanCount(1233)), []core.SearchResult{cochise}, false},
		{"feat collab", memory.ArtistResult(core.ProviderDeezer, "13", "Lil Yachty Feat. ian"), []core.SearchResult{yachty}, false},
		{"a real duo bigger than its namesake", memory.ArtistResult(core.ProviderDeezer, "14", "Simon & Garfunkel", memory.WithFanCount(2_000_000)), []core.SearchResult{simon}, true},
		{"a collab with none of its artists in the results", memory.ArtistResult(core.ProviderDeezer, "15", "DDG, Lil Yachty"), nil, true},
		{"a name with a comma in it", memory.ArtistResult(core.ProviderDeezer, "16", "Tyler, The Creator", memory.WithFanCount(9_000_000)), nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shell.DropCollabArtistCards(append(append([]core.SearchResult{}, tt.with...), tt.card))
			kept := false
			for _, r := range got {
				kept = kept || r.Title == tt.card.Title
			}
			if kept != tt.keeps {
				t.Errorf("%q kept = %v, want %v", tt.card.Title, kept, tt.keeps)
			}
			for _, solo := range tt.with {
				if !slices.Contains(memory.Titles(got), solo.Title) {
					t.Errorf("dropped the solo artist %q: %v", solo.Title, memory.Titles(got))
				}
			}
		})
	}
}

func TestDropCollabArtistCards_LeavesSongsWithCollabCreditsAlone(t *testing.T) {
	yachty := memory.ArtistResult(core.ProviderDeezer, "1", "Lil Yachty", memory.WithFanCount(5_000_000))
	song := memory.TrackResult(core.ProviderDeezer, "20", "POP IT", "DDG, Lil Yachty")

	if got := shell.DropCollabArtistCards([]core.SearchResult{yachty, song}); len(got) != 2 {
		t.Fatalf("got %v, want the song kept", memory.Titles(got))
	}
}

func TestRankAsServed_DropsCollabArtistCards(t *testing.T) {
	yachty := memory.ArtistResult(core.ProviderDeezer, "1", "Lil Yachty", memory.WithFanCount(5_000_000))
	collab := memory.ArtistResult(core.ProviderDeezer, "10", "DDG, Lil Yachty")

	got := shell.RankAsServed([][]core.SearchResult{{yachty, collab}}, "lil yachty", shell.RankOptions{})
	if len(got) != 1 {
		t.Fatalf("got %v, want only Lil Yachty", memory.Titles(got))
	}
}

func TestRankAsServed_ShowsSameNameArtistsAsOneCard(t *testing.T) {
	big := memory.ArtistResult(core.ProviderDeezer, "1", "Nirvana", memory.WithFanCount(5_000_000))
	small := memory.ArtistResult(core.ProviderDeezer, "2", "Nirvana", memory.WithFanCount(1_200))
	song := memory.TrackResult(core.ProviderDeezer, "t1", "Lithium", "Nirvana")

	got := shell.RankAsServed([][]core.SearchResult{{big, small, song}}, "nirvana", shell.RankOptions{})
	cards := slices.DeleteFunc(slices.Clone(got), func(r core.SearchResult) bool { return r.Kind != core.ResultKindArtist })
	if len(cards) != 1 {
		t.Fatalf("got %d Nirvana cards in %v, want 1", len(cards), memory.Titles(got))
	}
	if n := len(cards[0].Extras.CollapsedArtists); n != 1 {
		t.Errorf("the Nirvana card lists %d similarly named artists, want 1", n)
	}
}

func TestDropCollabArtistCards_KeepsArtistsAnotherProviderConfirms(t *testing.T) {
	fire := memory.ArtistResult(core.ProviderDeezer, "1", "Fire", memory.WithFanCount(9_000_000))
	band := memory.ArtistResult(core.ProviderDeezer, "2", "Earth, Wind & Fire", memory.WithFanCount(3_000_000))
	band.Sources = append(band.Sources, core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: "sp"})

	got := shell.DropCollabArtistCards([]core.SearchResult{fire, band})

	if !slices.Equal(memory.Titles(got), []string{"Fire", "Earth, Wind & Fire"}) {
		t.Fatalf("got %v, want the band Spotify also lists kept", memory.Titles(got))
	}
}

func TestDropCollabArtistCards_KeepsTheTopPick(t *testing.T) {
	yachty := memory.ArtistResult(core.ProviderDeezer, "1", "Lil Yachty", memory.WithFanCount(5_000_000))
	picked := memory.ArtistResult(core.ProviderDeezer, "2", "Simon & Garfunkel", memory.WithExtras(core.Extras{TopPick: true}))
	simon := memory.ArtistResult(core.ProviderDeezer, "3", "Simon", memory.WithFanCount(9_000_000))

	got := shell.DropCollabArtistCards([]core.SearchResult{yachty, simon, picked})

	if !slices.Contains(memory.Titles(got), "Simon & Garfunkel") {
		t.Fatalf("got %v, want the top pick kept", memory.Titles(got))
	}
}
