package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"altune/api/shared/music"
	"testing"
)

func ent(r domain.SearchResult) service.Entity {
	br := make(map[domain.Provider]int)
	for _, s := range r.Sources {
		br[s.Provider] = 0
	}
	return service.Entity{Result: r, BestRank: br}
}

func TestRank_ExactTitleOutranksPartial(t *testing.T) {
	exact := memory.DeezerTrack("Humble", "Artist A", 10)
	partial := memory.DeezerTrack("Humble Beginnings", "Artist B", 99)

	got := service.Rank([]service.Entity{ent(partial), ent(exact)}, "humble")

	if len(got) == 0 || got[0].Title != "Humble" {
		t.Fatalf("ranking = %v, want exact 'Humble' first", memory.Titles(got))
	}
}

func TestRank_DashVariantOutranksParenForRemasterQuery(t *testing.T) {
	dash := memory.DeezerTrack("Big Poppa - 2005 Remaster", "The Notorious B.I.G.", 50)
	paren := memory.DeezerTrack("Big Poppa (2007 Remaster)", "The Notorious B.I.G.", 99)

	got := service.Rank([]service.Entity{ent(paren), ent(dash)}, "big poppa 2005 remaster")

	if len(got) == 0 || got[0].Title != "Big Poppa - 2005 Remaster" {
		t.Fatalf("ranking = %v, want the dash-form variant first", memory.Titles(got))
	}
}

func TestRank_PopularityBreaksRelevanceTie(t *testing.T) {
	a := memory.DeezerTrack("Crazy", "Artist A", 30)
	b := memory.DeezerTrack("Crazy", "Artist B", 90)

	got := service.Rank([]service.Entity{ent(a), ent(b)}, "crazy")

	if len(got) != 2 || got[0].Subtitle != "Artist B" {
		t.Fatalf("ranking = %v, want the more popular 'Crazy' first", memory.Titles(got))
	}
}

func TestRank_SharesQueryWordGate(t *testing.T) {
	relevant := memory.DeezerTrack("Humble", "Artist A", 50)
	noise := memory.DeezerTrack("Completely Different", "Other", 99)

	got := service.Rank([]service.Entity{ent(noise), ent(relevant)}, "humble")

	if len(got) != 1 || got[0].Title != "Humble" {
		t.Fatalf("expected only the relevant result, got %v", memory.Titles(got))
	}
}

func TestRank_SingleCharQueryIsNotGatedOut(t *testing.T) {
	artist := memory.DeezerTrack("U", "U", 50)

	got := service.Rank([]service.Entity{ent(artist)}, "u")

	if len(got) != 1 {
		t.Fatalf("single-char query gated out every result, got %v", memory.Titles(got))
	}
}

func TestRank_BrowseableSourceGate(t *testing.T) {
	itunesAlbum := memory.Res(domain.ResultKindAlbum, "Humble", "Artist A", domain.ProviderITunes, memory.WithPopularity(99))
	trk := memory.DeezerTrack("Humble", "Artist A", 10)

	got := service.Rank([]service.Entity{ent(itunesAlbum), ent(trk)}, "humble")

	if len(got) != 1 || got[0].Kind != domain.ResultKindTrack {
		t.Fatalf("expected the album dropped (no Deezer source), got %v", memory.Titles(got))
	}
}

func TestRank_MultiSourceTiebreakWithinEqualRelevanceAndPopularity(t *testing.T) {
	single := memory.DeezerTrack("Crazy", "Artist A", 50)

	multi := memory.DeezerTrack("Crazy", "Artist A", 50)
	multi.Sources = append(multi.Sources, domain.ProviderLink{
		Provider: domain.ProviderITunes, ExternalID: "x", URL: "https://x",
	})
	multiEntity := service.Entity{
		Result:   multi,
		BestRank: map[domain.Provider]int{domain.ProviderDeezer: 0, domain.ProviderITunes: 0},
	}

	got := service.Rank([]service.Entity{ent(single), multiEntity}, "crazy")

	if len(got) != 2 || len(got[0].Sources) != 2 {
		t.Fatalf("expected the multi-source result first, got %v", memory.Titles(got))
	}
}

func TestIsLowConfidenceTail(t *testing.T) {
	tests := []struct {
		name string
		r    domain.SearchResult
		want bool
	}{
		{
			name: "single-source soundcloud, no identity → demoted",
			r:    memory.Track("che rest in bass encore type beat", "prodguy", domain.ProviderSoundCloud),
			want: true,
		},
		{
			name: "single-source spotify, no identity → never demoted",
			r:    memory.Track("Intro", "che rest in bass", domain.ProviderSpotify),
			want: false,
		},
		{
			name: "single-source soundcloud but carries album → rescued",
			r:    memory.Track("Real Song", "Artist", domain.ProviderSoundCloud, memory.WithAlbum("Real Album")),
			want: false,
		},
		{
			name: "single-source soundcloud but carries isrc → rescued",
			r:    memory.Track("Real Song", "Artist", domain.ProviderSoundCloud, memory.WithISRCCode("US1234567890")),
			want: false,
		},
		{
			name: "single-source deezer (curated catalog) → never demoted",
			r:    memory.Track("Real Song", "Artist", domain.ProviderDeezer),
			want: false,
		},
		{
			name: "single-source itunes (curated catalog) → never demoted",
			r:    memory.Track("Real Song", "Artist", domain.ProviderITunes),
			want: false,
		},
		{
			name: "multi-source soundcloud+deezer (corroborated) → never demoted",
			r:    memory.Track("BA$$", "che", domain.ProviderSoundCloud, memory.WithAlsoOn(domain.ProviderDeezer)),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.TailNoiseInTopK([]domain.SearchResult{tt.r}, 1) == 1; got != tt.want {
				t.Errorf("counted as tail noise = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRankWith_DemotesUGCNoiseBelowCleanResult(t *testing.T) {
	junk := memory.Track("rest in bass encore type beat", "prodguy", domain.ProviderSoundCloud)
	clean := memory.DeezerTrack("Encore", "Che", 10)

	base := service.Rank([]service.Entity{ent(clean), ent(junk)}, "rest in bass encore")
	if len(base) != 2 || base[0].Subtitle != "prodguy" {
		t.Fatalf("baseline precondition: expected junk first on relevance, got %v", memory.Titles(base))
	}

	got := service.RankWith([]service.Entity{ent(clean), ent(junk)}, "rest in bass encore", service.RankOptions{TailDemotion: true})
	if len(got) != 2 || got[0].Subtitle != "Che" {
		t.Fatalf("with demotion: expected clean 'Che' first, got %v", memory.Titles(got))
	}
	if got[1].Subtitle != "prodguy" {
		t.Fatalf("with demotion: expected UGC noise last, got %v", memory.Titles(got))
	}
}

func TestRankWith_NilPredicateMatchesRank(t *testing.T) {
	junk := memory.Track("crazy bootleg edit", "uploader", domain.ProviderSoundCloud)
	clean := memory.DeezerTrack("Crazy", "Gnarls Barkley", 50)
	entities := []service.Entity{ent(clean), ent(junk)}

	a := service.Rank(entities, "crazy")
	b := service.RankWith(entities, "crazy", service.RankOptions{})
	if len(a) != len(b) {
		t.Fatalf("length mismatch: %v vs %v", memory.Titles(a), memory.Titles(b))
	}
	for i := range a {
		if a[i].Title != b[i].Title || a[i].Subtitle != b[i].Subtitle {
			t.Fatalf("ordering mismatch at %d: %v vs %v", i, memory.Titles(a), memory.Titles(b))
		}
	}
}

func TestRankWith_BehavioralScoresMapAppliedBySignature(t *testing.T) {
	satisfied := memory.DeezerTrack("Humble", "Kendrick Lamar", 10)
	skipped := memory.DeezerTrack("Humble", "Cover Band", 90)
	entities := []service.Entity{ent(skipped), ent(satisfied)}

	scores := map[string]float64{
		domain.ResultSignature(satisfied): 2.5,
		domain.ResultSignature(skipped):   -1.0,
	}
	got := service.RankWith(entities, "humble", service.RankOptions{Behavioral: scores})
	if got[0].Subtitle != "Kendrick Lamar" {
		t.Fatalf("want the behaviorally satisfied result first, got %q by %q", got[0].Title, got[0].Subtitle)
	}

	plain := service.Rank(entities, "humble")
	if plain[0].Subtitle != "Cover Band" {
		t.Fatalf("inert path: want the popular result first, got %q", plain[0].Subtitle)
	}
}

func TestRankPipelineNoReshape_SkipsListShaping(t *testing.T) {
	group := []domain.SearchResult{}
	for _, title := range []string{"Humble A", "Humble B", "Humble C", "Humble D", "Humble E", "Humble F"} {
		group = append(group, memory.DeezerTrack(title, "Kendrick Lamar", 50))
	}
	perProvider := [][]domain.SearchResult{group}

	without := service.RankPipelineNoReshape(perProvider, "humble")
	if len(without) != 6 {
		t.Fatalf("no-reshape results = %d, want all 6", len(without))
	}
	with := service.RankPipeline(perProvider, "humble")
	if len(with) > len(without) {
		t.Fatalf("reshaped %d > unshaped %d — reshape must never invent results", len(with), len(without))
	}
}

func twoSourceTrack(title, artist string, rank int64) domain.SearchResult {
	return memory.Track(title, artist, domain.ProviderITunes,
		memory.WithProviderRank(rank),
		memory.WithSource(domain.ProviderMusicBrainz, title+":mb", "https://x/"+title))
}

func TestProminence_OffBuriesArtist_OnLiftsIt(t *testing.T) {
	artist := memory.Res(domain.ResultKindArtist, "Boston", "", domain.ProviderDeezer, memory.WithFanCount(5_000_000))
	trk := twoSourceTrack("Boston", "Augustana", 50_000)
	entities := []service.Entity{ent(trk), ent(artist)}

	off := service.Rank(entities, "boston")
	if off[0].Kind != domain.ResultKindTrack {
		t.Fatalf("prominence OFF: want track buried-state first, got %s %q", off[0].Kind, off[0].Title)
	}

	on := service.RankWith(entities, "boston", service.RankOptions{CrossKindProminence: true})
	if on[0].Kind != domain.ResultKindArtist {
		t.Fatalf("prominence ON: want artist first, got %s %q", on[0].Kind, on[0].Title)
	}
}

func TestProminence_ObscureArtistStaysBelowProminentTrack(t *testing.T) {
	artist := memory.Res(domain.ResultKindArtist, "FireWork", "", domain.ProviderDeezer, memory.WithFanCount(30))
	trk := twoSourceTrack("Firework", "Katy Perry", 900_000)
	entities := []service.Entity{ent(artist), ent(trk)}

	on := service.RankWith(entities, "firework", service.RankOptions{CrossKindProminence: true})
	if on[0].Kind != domain.ResultKindTrack {
		t.Fatalf("prominence ON: want prominent track first, got %s %q", on[0].Kind, on[0].Title)
	}
}

func TestProminence_SameKindEqualProminenceFallsThrough(t *testing.T) {
	hi := memory.Track("Echo", "Artist Hi", domain.ProviderDeezer)
	hi.ProviderRank = 900_000
	lo := memory.Track("Echo", "Artist Lo", domain.ProviderDeezer)
	lo.ProviderRank = 900_000
	entities := []service.Entity{ent(hi), ent(lo)}

	off := service.Rank(entities, "echo")
	on := service.RankWith(entities, "echo", service.RankOptions{CrossKindProminence: true})

	if len(off) != len(on) {
		t.Fatalf("length changed: off %d on %d", len(off), len(on))
	}
	for i := range off {
		if off[i].Subtitle != on[i].Subtitle {
			t.Fatalf("same-kind order changed at %d: off %q on %q", i, off[i].Subtitle, on[i].Subtitle)
		}
	}
}

func TestTailNoiseInTopK(t *testing.T) {
	clean := memory.DeezerTrack("Clean", "Artist", 50)
	noise := memory.Track("type beat", "uploader", domain.ProviderSoundCloud)
	results := []domain.SearchResult{clean, noise, noise, clean}

	if got := service.TailNoiseInTopK(results, 5); got != 2 {
		t.Errorf("top-5 noise = %d, want 2", got)
	}
	if got := service.TailNoiseInTopK(results, 1); got != 0 {
		t.Errorf("top-1 noise = %d, want 0 (clean result first)", got)
	}
	if got := service.TailNoiseInTopK(nil, 5); got != 0 {
		t.Errorf("empty = %d, want 0", got)
	}
}

func norm(raw string) string { return music.NormalizeForMatch(raw) }

func indexOfTitle(results []domain.SearchResult, title string) int {
	for i, r := range results {
		if r.Title == title {
			return i
		}
	}
	return -1
}

func countTitle(results []domain.SearchResult, title string) int {
	n := 0
	for _, r := range results {
		if r.Title == title {
			n++
		}
	}
	return n
}

func inTopN(t *testing.T, got []domain.SearchResult, n int, wantTitle string) {
	t.Helper()
	limit := n
	if len(got) < limit {
		limit = len(got)
	}
	for _, r := range got[:limit] {
		if r.Title == wantTitle {
			return
		}
	}
	t.Fatalf("want %q in top-%d, got order %v", wantTitle, n, memory.Titles(got))
}

func TestRankPipeline_GateDominatesPopularity(t *testing.T) {
	itunesOnlyAlbum := memory.Res(domain.ResultKindAlbum, "Mirage", "Some Artist", domain.ProviderITunes, memory.WithPopularity(1_000_000))
	deezerTrack := memory.DeezerTrack("Mirage", "Some Artist", 10)

	got := service.RankPipeline([][]domain.SearchResult{{itunesOnlyAlbum}, {deezerTrack}}, norm("Mirage"))

	if len(got) == 0 {
		t.Fatalf("expected the browseable track to survive, got empty")
	}
	for _, r := range got {
		if r.Kind == domain.ResultKindAlbum {
			t.Fatalf("non-browseable album leaked into results despite the gate: %v", memory.Titles(got))
		}
	}
}

func TestRankPipeline_NoKindFavoritism(t *testing.T) {
	albumFirst := memory.DeezerAlbum("Echo", "Band", 50)
	trackSecond := memory.DeezerTrack("Echo", "Band", 50)

	got := service.RankPipeline([][]domain.SearchResult{{albumFirst, trackSecond}}, norm("Echo"))

	albumPos, trackPos := -1, -1
	for i, r := range got {
		switch r.Kind {
		case domain.ResultKindAlbum:
			albumPos = i
		case domain.ResultKindTrack:
			trackPos = i
		case domain.ResultKindUnknown, domain.ResultKindArtist, domain.ResultKindPlaylist:
			t.Fatalf("unexpected result kind %v in the ranked output", r.Kind)
		}
	}
	if albumPos == -1 || trackPos == -1 {
		t.Fatalf("expected both album and track to survive, got %v", memory.Titles(got))
	}
	if albumPos > trackPos {
		t.Fatalf("kind favoritism: track was promoted above the album that preceded it in input (album=%d track=%d)", albumPos, trackPos)
	}
}

func TestRankPipeline_DiversityPreservesOrder(t *testing.T) {
	in := []domain.SearchResult{
		memory.DeezerTrack("Song A", "Solo", 90),
		memory.DeezerTrack("Song B", "Solo", 80),
		memory.DeezerTrack("Song C", "Solo", 70),
		memory.DeezerTrack("Song D", "Solo", 60),
		memory.DeezerTrack("Song E", "Solo", 50),
	}
	got := service.RankPipeline([][]domain.SearchResult{in}, norm("Solo"))

	order := []string{"Song A", "Song B", "Song C", "Song D", "Song E"}
	prev := -1
	for _, title := range order {
		idx := indexOfTitle(got, title)
		if idx == -1 {
			t.Fatalf("%q dropped by the pipeline: %v", title, memory.Titles(got))
		}
		if idx <= prev {
			t.Fatalf("diversity promoted %q above its popularity rank: %v", title, memory.Titles(got))
		}
		prev = idx
	}
}

func TestRankPipeline_CollapseKeepsSurvivors(t *testing.T) {
	auroraLow := memory.DeezerArtist("Aurora", 40)
	auroraHigh := memory.DeezerArtist("Aurora", 95)
	auroraBorealis := memory.DeezerArtist("Aurora Borealis", 30)

	got := service.RankPipeline(
		[][]domain.SearchResult{{auroraLow}, {auroraHigh}, {auroraBorealis}},
		norm("Aurora"),
	)

	if c := countTitle(got, "Aurora"); c != 1 {
		t.Fatalf("expected the two 'Aurora' artists to collapse to 1, got %d: %v", c, memory.Titles(got))
	}
	if indexOfTitle(got, "Aurora Borealis") == -1 {
		t.Fatalf("distinct artist 'Aurora Borealis' was wrongly collapsed: %v", memory.Titles(got))
	}
	survivor := got[indexOfTitle(got, "Aurora")]
	if survivor.Popularity != 95 {
		t.Fatalf("collapse kept the wrong (less popular) survivor: pop=%v", survivor.Popularity)
	}
}

func TestRankPipeline_CanonicalTopThree(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		groups    [][]domain.SearchResult
		wantTitle string
	}{
		{
			name:  "humble surfaces the kendrick track despite a more popular same-name artist",
			query: "Humble",
			groups: [][]domain.SearchResult{
				{memory.DeezerArtist("Humble", 90)},
				{memory.DeezerTrack("HUMBLE.", "Kendrick Lamar", 40)},
				{memory.DeezerAlbum("Humble", "Some Artist", 30)},
			},
			wantTitle: "HUMBLE.",
		},
		{
			name:  "drake the artist surfaces among many drake tracks",
			query: "Drake",
			groups: [][]domain.SearchResult{
				{memory.DeezerArtist("Drake", 100)},
				{
					memory.DeezerTrack("God's Plan", "Drake", 999),
					memory.DeezerTrack("Hotline Bling", "Drake", 950),
					memory.DeezerTrack("In My Feelings", "Drake", 900),
					memory.DeezerTrack("One Dance", "Drake", 880),
				},
			},
			wantTitle: "Drake",
		},
		{
			name:  "kendrick lamar humble lands the specific track",
			query: "Kendrick Lamar Humble",
			groups: [][]domain.SearchResult{
				{memory.DeezerArtist("Humble", 90)},
				{memory.DeezerTrack("HUMBLE.", "Kendrick Lamar", 40)},
				{memory.DeezerTrack("DNA.", "Kendrick Lamar", 55)},
			},
			wantTitle: "HUMBLE.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.RankPipeline(tt.groups, norm(tt.query))
			inTopN(t, got, 3, tt.wantTitle)
		})
	}
}

func TestRank_ProvidersTopPickOutranksASameTitleSongByAnotherArtist(t *testing.T) {
	song := memory.DeezerTrack("Cochise", "Audioslave", 90)
	rapper := memory.Res(domain.ResultKindArtist, "Cochise", "", domain.ProviderSpotify, memory.WithAlsoOn(domain.ProviderDeezer))

	base := service.Rank([]service.Entity{ent(rapper), ent(song)}, "cochise")
	if len(base) != 2 || base[0].Kind != domain.ResultKindTrack {
		t.Fatalf("baseline precondition: expected the Audioslave song first, got %v", memory.Titles(base))
	}

	got := service.Rank([]service.Entity{ent(song), ent(memory.With(rapper, memory.WithTopPick()))}, "cochise")
	if len(got) != 2 || got[0].Kind != domain.ResultKindArtist {
		t.Fatalf("ranking = %v, want Spotify's top pick (the artist) first", memory.Titles(got))
	}
}

func TestRank_TopPickStillHasToShareAQueryWord(t *testing.T) {
	unrelated := memory.Res(domain.ResultKindArtist, "Someone Else", "", domain.ProviderSpotify, memory.WithTopPick())
	match := memory.DeezerTrack("Humble", "Kendrick Lamar", 10)

	got := service.Rank([]service.Entity{ent(unrelated), ent(match)}, "humble")
	if len(got) != 1 || got[0].Title != "Humble" {
		t.Fatalf("ranking = %v, want only the result that shares a query word", memory.Titles(got))
	}
}

func TestRankWith_DemotedTopPickStaysBelowCleanResults(t *testing.T) {
	junk := memory.Track("rest in bass encore type beat", "prodguy", domain.ProviderSoundCloud, memory.WithTopPick())
	clean := memory.DeezerTrack("Encore", "Che", 10)

	got := service.RankWith([]service.Entity{ent(junk), ent(clean)}, "rest in bass encore", service.RankOptions{TailDemotion: true})
	if len(got) != 2 || got[0].Subtitle != "Che" {
		t.Fatalf("ranking = %v, want the clean result above the demoted top pick", memory.Titles(got))
	}
}

func pickedArtist(name string) domain.SearchResult {
	return memory.Res(domain.ResultKindArtist, name, "", domain.ProviderSpotify, memory.WithAlsoOn(domain.ProviderDeezer), memory.WithTopPick())
}

func TestRank_ThePickedArtistsSongsOutrankSameTitleSongsByOthers(t *testing.T) {
	other := memory.DeezerTrack("Cochise", "Audioslave", 90)
	own := memory.DeezerTrack("Hatchback", "Cochise", 10)

	got := service.Rank([]service.Entity{ent(other), ent(own), ent(pickedArtist("Cochise"))}, "cochise")

	want := []string{"Cochise", "Hatchback", "Cochise"}
	if len(got) != 3 || got[1].Subtitle != "Cochise" || got[2].Subtitle != "Audioslave" {
		t.Fatalf("ranking = %v by %v, want %v (pick, its song, then Audioslave's)", memory.Titles(got), memory.Subtitles(got), want)
	}
}

func TestRank_ThePickedArtistsSongsOutrankLookalikeArtists(t *testing.T) {
	lookalike := memory.Res(domain.ResultKindArtist, "Drake Bell", "", domain.ProviderDeezer, memory.WithAlsoOn(domain.ProviderSpotify))
	lookalikeSong := memory.DeezerTrack("Found a Way", "Drake Bell", 80)
	own := memory.DeezerTrack("One Dance", "Drake", 10)

	got := service.Rank([]service.Entity{ent(lookalike), ent(lookalikeSong), ent(own), ent(pickedArtist("Drake"))}, "drake")

	if len(got) != 4 || got[0].Title != "Drake" || got[1].Title != "One Dance" {
		t.Fatalf("ranking = %v, want Drake then One Dance above Drake Bell", memory.Titles(got))
	}
}

func TestCreditsArtist(t *testing.T) {
	tests := []struct {
		name, artist, credit string
		want                 bool
	}{
		{"main artist", "Drake", "Drake", true},
		{"different case", "Drake", "DRAKE", true},
		{"listed with a comma", "Drake", "Future, Drake", true},
		{"listed with an ampersand", "Drake", "Future & Drake", true},
		{"featured", "Drake", "Future feat. Drake", true},
		{"a name with a comma in it", "Tyler, The Creator", "Tyler, The Creator", true},
		{"a longer name that starts the same", "Drake", "Drake Bell", false},
		{"someone else", "Drake", "Audioslave", false},
		{"no credit", "Drake", "", false},
		{"a name made of symbols", "¥$", "¥$", true},
		{"a symbol name listed with others", "¥$", "¥$, Kanye West", true},
		{"another symbol name", "¥$", "$$$", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			song := memory.DeezerTrack("Some Song", tt.credit, 10)
			decoy := memory.DeezerTrack("Some Song", "Someone Else", 99)

			got := service.Rank([]service.Entity{ent(decoy), ent(song), ent(pickedArtist(tt.artist))}, "")

			if len(got) != 3 {
				t.Fatalf("ranking = %v by %v, want the pick and both songs", memory.Titles(got), memory.Subtitles(got))
			}
			if credited := got[1].Subtitle == tt.credit; credited != tt.want {
				t.Errorf("credit %q ranked as the picked artist %q's song = %v, want %v (ranking by %v)", tt.credit, tt.artist, credited, tt.want, memory.Subtitles(got))
			}
		})
	}
}

func TestRank_ATrackPickDoesNotLiftItsArtistsOtherSongs(t *testing.T) {
	pick := memory.Track("Humble", "Kendrick Lamar", domain.ProviderDeezer, memory.WithPopularity(10), memory.WithTopPick())
	exact := memory.DeezerTrack("Humble", "Someone", 50)
	sameArtist := memory.DeezerTrack("Humble Beginnings", "Kendrick Lamar", 99)

	got := service.Rank([]service.Entity{ent(sameArtist), ent(exact), ent(pick)}, "humble")

	if len(got) != 3 || got[0].Subtitle != "Kendrick Lamar" || got[1].Subtitle != "Someone" {
		t.Fatalf("ranking = %v by %v, want the pick, then the exact title, then the partial", memory.Titles(got), memory.Subtitles(got))
	}
}

func TestRank_CorroboratedResultOutranksABetterSingleProviderRank(t *testing.T) {
	single := memory.DeezerTrack("Echo", "Artist A", 10)
	corroborated := memory.Track("Echo", "Artist B", domain.ProviderDeezer, memory.WithPopularity(10), memory.WithAlsoOn(domain.ProviderSpotify))
	entities := []service.Entity{
		{Result: single, BestRank: map[domain.Provider]int{domain.ProviderDeezer: 0}},
		{Result: corroborated, BestRank: map[domain.Provider]int{domain.ProviderDeezer: 200, domain.ProviderSpotify: 200}},
	}

	got := service.Rank(entities, "echo")

	if len(got) != 2 || got[0].Subtitle != "Artist B" {
		t.Fatalf("ranking = %v, want the two-provider Artist B first over the single provider's better rank", memory.Subtitles(got))
	}
}

func TestRankByProviderOrder_PutsWhatProvidersAgreeIsFirstOnTop(t *testing.T) {
	deezer := []domain.SearchResult{
		memory.DeezerTrack("Halo", "Beyoncé", 10),
		memory.DeezerArtist("Beyoncé", 99),
	}
	itunes := []domain.SearchResult{
		memory.Track("Halo", "Beyoncé", domain.ProviderITunes),
		memory.Track("Single Ladies", "Beyoncé", domain.ProviderITunes),
	}

	got := service.RankByProviderOrder([][]domain.SearchResult{deezer, itunes})

	if len(got) != 3 || got[0].Title != "Halo" {
		t.Fatalf("ranking = %v, want the Halo both providers put first, then the rest", memory.Titles(got))
	}
}

func TestRankPipeline_KeepsTheArtistAProviderMatchedToAMisspelledQuery(t *testing.T) {
	providerAnswer := [][]domain.SearchResult{{
		memory.DeezerArtist("Beyoncé", 95),
		memory.DeezerTrack("Halo", "Beyoncé", 90),
	}}

	got := service.RankPipeline(providerAnswer, norm("beyonse"))

	if len(got) == 0 || got[0].Title != "Beyoncé" {
		t.Fatalf("ranking for %q = %v, want the provider's Beyoncé first", "beyonse", memory.Titles(got))
	}
}
