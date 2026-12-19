package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	"altune/api/shared/music"
	"slices"
	"testing"
)

func ent(r core.SearchResult) shell.Entity {
	br := make(map[core.Provider]int)
	for _, s := range r.Sources {
		br[s.Provider] = 0
	}
	return shell.Entity{Result: r, BestRank: br}
}

func votesOf(t *testing.T, weights map[string]float64) core.Votes {
	t.Helper()
	names := core.VoteFeatureNames()
	w := make([]float64, len(names))
	for i, name := range names {
		w[i] = weights[name]
	}
	votes, err := core.NewVotes(names, w)
	if err != nil {
		t.Fatal(err)
	}
	return votes
}

func rank(entities []shell.Entity, queryNorm string) []core.SearchResult {
	return shell.RankWith(entities, queryNorm, shell.RankOptions{Votes: memory.SyntheticVotes()})
}

func pipeline(groups [][]core.SearchResult, queryNorm string) []core.SearchResult {
	return shell.RankAsServed(groups, queryNorm, shell.RankOptions{Votes: memory.SyntheticVotes()})
}

func TestRankAsServed_StoredRelevanceRanksAsTheQueryDoesAndNeedsNoQueryText(t *testing.T) {
	groups := [][]core.SearchResult{
		{memory.DeezerTrack("Humble Beginnings", "Artist B", 99), memory.DeezerTrack("Humble", "Artist A", 10), memory.DeezerTrack("Other", "Artist C", 50)},
		{memory.TrackFrom(core.ProviderSpotify, "s1", "Humble", "Artist A")},
	}
	byQuery := shell.RankAsServed(groups, "humble", shell.RankOptions{Votes: memory.SyntheticVotes()})

	stored := shell.RankAsServed(groups, "", shell.RankOptions{Votes: memory.SyntheticVotes(), Relevance: core.RelevanceOf("humble", groups)})

	if len(stored) == 0 || len(stored) != len(byQuery) {
		t.Fatalf("stored ranking has %d results, the query ranking %d", len(stored), len(byQuery))
	}
	for i := range stored {
		if core.ResultSignature(stored[i]) != core.ResultSignature(byQuery[i]) {
			t.Errorf("position %d: stored relevance gives %q, the query gives %q", i, stored[i].Title, byQuery[i].Title)
		}
	}
}

func multiProviderSlate() [][]core.SearchResult {
	deezer := memory.NewResult(core.ResultKindTrack, "Humble", memory.WithSubtitle("Artist A"),
		memory.WithISRCCode("USAAA2600001"), memory.WithSource(core.ProviderDeezer, "d1", ""))
	spotify := memory.NewResult(core.ResultKindTrack, "Humble Remastered Edition", memory.WithSubtitle("Artist A"),
		memory.WithISRCCode("USAAA2600001"), memory.WithSource(core.ProviderSpotify, "s1", ""))
	other := memory.NewResult(core.ResultKindTrack, "Humble Beginnings", memory.WithSubtitle("Artist B"),
		memory.WithISRCCode("USBBB2600002"), memory.WithSource(core.ProviderSpotify, "s2", ""))
	unrelated := memory.NewResult(core.ResultKindTrack, "Other Song", memory.WithSubtitle("Artist C"),
		memory.WithISRCCode("USCCC2600003"), memory.WithSource(core.ProviderDeezer, "d3", ""))
	return [][]core.SearchResult{{deezer, unrelated}, {spotify, other}}
}

func TestVoteSlate_TheRelevanceTheFitSeesForEachEntityIsWhatServingUses(t *testing.T) {
	groups := multiProviderSlate()
	stored := core.RelevanceOf("humble", groups)
	relevanceColumn := slices.Index(core.VoteFeatureNames(), "relevance")

	servedResults, servedRows := shell.VoteSlate(groups, "humble", memory.SyntheticMatcher())
	fitResults, fitRows := shell.VoteSlateStored(groups, stored, memory.SyntheticMatcher())

	if len(servedResults) != 2 || len(fitResults) != len(servedResults) {
		t.Fatalf("served %v, fit %v, want the two eligible entities in both: the merged Humble and Humble Beginnings", memory.Titles(servedResults), memory.Titles(fitResults))
	}
	for i := range servedResults {
		if servedRows[i][relevanceColumn] != fitRows[i][relevanceColumn] || core.ResultSignature(servedResults[i]) != core.ResultSignature(fitResults[i]) {
			t.Errorf("entity %q: served relevance %v, fit relevance %v", servedResults[i].Title, servedRows[i][relevanceColumn], fitRows[i][relevanceColumn])
		}
		best, _ := stored.Of(fitResults[i])
		if fitRows[i][relevanceColumn] != best {
			t.Errorf("entity %q: relevance %v is not the best of its members' stored relevance %v", fitResults[i].Title, fitRows[i][relevanceColumn], best)
		}
	}
	merged := fitResults[0]
	if len(merged.Sources) != 2 {
		t.Fatalf("first entity %q has %d sources, want the Deezer and Spotify items merged by ISRC", merged.Title, len(merged.Sources))
	}
}

func TestRankAsServed_AStoredRelevanceFromTheCaptureRanksAsTheLiveQueryDoes(t *testing.T) {
	groups := multiProviderSlate()
	opts := shell.RankOptions{Matcher: memory.SyntheticMatcher(), Votes: memory.SyntheticVotes()}
	live := shell.RankAsServed(groups, "humble", opts)
	opts.Relevance = core.RelevanceOf("humble", groups)

	fit := shell.RankAsServed(groups, "", opts)

	if len(live) == 0 || len(live) != len(fit) {
		t.Fatalf("live %v, fit %v", memory.Titles(live), memory.Titles(fit))
	}
	for i := range live {
		if core.ResultSignature(live[i]) != core.ResultSignature(fit[i]) {
			t.Errorf("position %d: live %q, from stored relevance %q", i, live[i].Title, fit[i].Title)
		}
	}
}

func TestRank_ExactTitleOutranksPartial(t *testing.T) {
	exact := memory.DeezerTrack("Humble", "Artist A", 10)
	partial := memory.DeezerTrack("Humble Beginnings", "Artist B", 99)

	got := rank([]shell.Entity{ent(partial), ent(exact)}, "humble")

	if len(got) == 0 || got[0].Title != "Humble" {
		t.Fatalf("ranking = %v, want exact 'Humble' first", memory.Titles(got))
	}
}

func TestRank_DashVariantOutranksParenForRemasterQuery(t *testing.T) {
	dash := memory.DeezerTrack("Big Poppa - 2005 Remaster", "The Notorious B.I.G.", 50)
	paren := memory.DeezerTrack("Big Poppa (2007 Remaster)", "The Notorious B.I.G.", 99)

	got := rank([]shell.Entity{ent(paren), ent(dash)}, "big poppa 2005 remaster")

	if len(got) == 0 || got[0].Title != "Big Poppa - 2005 Remaster" {
		t.Fatalf("ranking = %v, want the dash-form variant first", memory.Titles(got))
	}
}

func TestRank_SharesQueryWordGate(t *testing.T) {
	relevant := memory.DeezerTrack("Humble", "Artist A", 50)
	noise := memory.DeezerTrack("Completely Different", "Other", 99)

	got := rank([]shell.Entity{ent(noise), ent(relevant)}, "humble")

	if len(got) != 1 || got[0].Title != "Humble" {
		t.Fatalf("expected only the relevant result, got %v", memory.Titles(got))
	}
}

func TestRank_SingleCharQueryIsNotGatedOut(t *testing.T) {
	artist := memory.DeezerTrack("U", "U", 50)

	got := rank([]shell.Entity{ent(artist)}, "u")

	if len(got) != 1 {
		t.Fatalf("single-char query gated out every result, got %v", memory.Titles(got))
	}
}

func TestRank_BrowseableSourceGate(t *testing.T) {
	itunesAlbum := memory.Res(core.ResultKindAlbum, "Humble", "Artist A", core.ProviderITunes, memory.WithPopularity(99))
	trk := memory.DeezerTrack("Humble", "Artist A", 10)

	got := rank([]shell.Entity{ent(itunesAlbum), ent(trk)}, "humble")

	if len(got) != 1 || got[0].Kind != core.ResultKindTrack {
		t.Fatalf("expected the album dropped (no Deezer source), got %v", memory.Titles(got))
	}
}

func TestRank_AResultSeveralProvidersReturnOutranksTheSameResultFromOne(t *testing.T) {
	single := memory.DeezerTrack("Crazy", "Artist A", 50)

	multi := memory.DeezerTrack("Crazy", "Artist A", 50)
	multi.Sources = append(multi.Sources, core.ProviderLink{
		Provider: core.ProviderITunes, ExternalID: "x", URL: "https://x",
	})
	multiEntity := shell.Entity{
		Result:   multi,
		BestRank: map[core.Provider]int{core.ProviderDeezer: 0, core.ProviderITunes: 0},
	}

	got := rank([]shell.Entity{ent(single), multiEntity}, "crazy")

	if len(got) != 2 || len(got[0].Sources) != 2 {
		t.Fatalf("expected the multi-source result first, got %v", memory.Titles(got))
	}
}

func TestIsLowConfidenceTail(t *testing.T) {
	tests := []struct {
		name string
		r    core.SearchResult
		want bool
	}{
		{
			name: "single-source soundcloud, no identity is a tail",
			r:    memory.Track("che rest in bass encore type beat", "prodguy", core.ProviderSoundCloud),
			want: true,
		},
		{
			name: "single-source spotify, no identity is not",
			r:    memory.Track("Intro", "che rest in bass", core.ProviderSpotify),
			want: false,
		},
		{
			name: "single-source soundcloud but carries album is not",
			r:    memory.Track("Real Song", "Artist", core.ProviderSoundCloud, memory.WithAlbum("Real Album")),
			want: false,
		},
		{
			name: "single-source soundcloud but carries isrc is not",
			r:    memory.Track("Real Song", "Artist", core.ProviderSoundCloud, memory.WithISRCCode("US1234567890")),
			want: false,
		},
		{
			name: "single-source deezer is not",
			r:    memory.Track("Real Song", "Artist", core.ProviderDeezer),
			want: false,
		},
		{
			name: "single-source itunes is not",
			r:    memory.Track("Real Song", "Artist", core.ProviderITunes),
			want: false,
		},
		{
			name: "multi-source soundcloud+deezer is not",
			r:    memory.Track("BA$$", "che", core.ProviderSoundCloud, memory.WithAlsoOn(core.ProviderDeezer)),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shell.TailNoiseInTopK([]core.SearchResult{tt.r}, 1) == 1; got != tt.want {
				t.Errorf("counted as tail noise = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRank_TheTailFeatureIsAVoteTheWeightsDecide(t *testing.T) {
	junk := memory.Track("Crazy", "uploader", core.ProviderSoundCloud)
	clean := memory.DeezerTrack("Crazy", "Gnarls Barkley", 50)
	entities := []shell.Entity{ent(junk), ent(clean)}
	opts := func(tail float64) shell.RankOptions {
		return shell.RankOptions{Votes: votesOf(t, map[string]float64{"relevance": 1, "low_confidence_tail": tail})}
	}

	if got := shell.RankWith(entities, "crazy", opts(0)); got[0].Subtitle != "Gnarls Barkley" {
		t.Fatalf("with no tail weight the name tie-break gives %v, want Gnarls Barkley first", memory.Subtitles(got))
	}
	if got := shell.RankWith(entities, "crazy", opts(-1)); got[0].Subtitle != "Gnarls Barkley" || got[1].Subtitle != "uploader" {
		t.Errorf("with a negative tail weight: %v, want the tail result last", memory.Subtitles(got))
	}
	if got := shell.RankWith(entities, "crazy", opts(1)); got[0].Subtitle != "uploader" {
		t.Errorf("with a positive tail weight: %v, want the tail result first, since the weights decide", memory.Subtitles(got))
	}
}

func TestRank_WithoutFittedVotesEverythingTiesAndTheNameDecides(t *testing.T) {
	a := memory.DeezerTrack("Crazy", "B Artist", 50)
	b := memory.DeezerTrack("Crazy", "A Artist", 50)

	got := shell.RankWith([]shell.Entity{ent(a), ent(b)}, "crazy", shell.RankOptions{})

	if got[0].Subtitle != "A Artist" {
		t.Errorf("ranking = %v, want subtitle order when no vote is cast", memory.Subtitles(got))
	}
}

func TestTailNoiseInTopK(t *testing.T) {
	clean := memory.DeezerTrack("Clean", "Artist", 50)
	noise := memory.Track("type beat", "uploader", core.ProviderSoundCloud)
	results := []core.SearchResult{clean, noise, noise, clean}

	if got := shell.TailNoiseInTopK(results, 5); got != 2 {
		t.Errorf("top-5 noise = %d, want 2", got)
	}
	if got := shell.TailNoiseInTopK(results, 1); got != 0 {
		t.Errorf("top-1 noise = %d, want 0 (clean result first)", got)
	}
	if got := shell.TailNoiseInTopK(nil, 5); got != 0 {
		t.Errorf("empty = %d, want 0", got)
	}
}

func norm(raw string) string { return music.NormalizeForMatch(raw) }

func indexOfTitle(results []core.SearchResult, title string) int {
	for i, r := range results {
		if r.Title == title {
			return i
		}
	}
	return -1
}

func countTitle(results []core.SearchResult, title string) int {
	n := 0
	for _, r := range results {
		if r.Title == title {
			n++
		}
	}
	return n
}

func inTopN(t *testing.T, got []core.SearchResult, n int, wantTitle string) {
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

func TestRankAsServed_GateDominatesPopularity(t *testing.T) {
	itunesOnlyAlbum := memory.Res(core.ResultKindAlbum, "Mirage", "Some Artist", core.ProviderITunes, memory.WithPopularity(1_000_000))
	deezerTrack := memory.DeezerTrack("Mirage", "Some Artist", 10)

	got := pipeline([][]core.SearchResult{{itunesOnlyAlbum}, {deezerTrack}}, norm("Mirage"))

	if len(got) == 0 {
		t.Fatalf("expected the browseable track to survive, got empty")
	}
	for _, r := range got {
		if r.Kind == core.ResultKindAlbum {
			t.Fatalf("non-browseable album leaked into results despite the gate: %v", memory.Titles(got))
		}
	}
}

func TestRankAsServed_NoKindFavoritism(t *testing.T) {
	albumFirst := memory.DeezerAlbum("Echo", "Band", 50)
	trackSecond := memory.DeezerTrack("Echo", "Band", 50)

	got := pipeline([][]core.SearchResult{{albumFirst, trackSecond}}, norm("Echo"))

	albumPos, trackPos := -1, -1
	for i, r := range got {
		switch r.Kind {
		case core.ResultKindAlbum:
			albumPos = i
		case core.ResultKindTrack:
			trackPos = i
		case core.ResultKindUnknown, core.ResultKindArtist, core.ResultKindPlaylist:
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

func TestRankAsServed_KeepsProviderOrderForOneArtist(t *testing.T) {
	in := []core.SearchResult{
		memory.DeezerTrack("Song A", "Solo", 90),
		memory.DeezerTrack("Song B", "Solo", 80),
		memory.DeezerTrack("Song C", "Solo", 70),
		memory.DeezerTrack("Song D", "Solo", 60),
		memory.DeezerTrack("Song E", "Solo", 50),
	}
	got := pipeline([][]core.SearchResult{in}, norm("Solo"))

	order := []string{"Song A", "Song B", "Song C", "Song D", "Song E"}
	prev := -1
	for _, title := range order {
		idx := indexOfTitle(got, title)
		if idx == -1 {
			t.Fatalf("%q dropped by the pipeline: %v", title, memory.Titles(got))
		}
		if idx <= prev {
			t.Fatalf("%q moved above its provider rank: %v", title, memory.Titles(got))
		}
		prev = idx
	}
}

func TestRankAsServed_CollapseKeepsSurvivors(t *testing.T) {
	auroraLow := memory.DeezerArtist("Aurora", 40)
	auroraHigh := memory.DeezerArtist("Aurora", 95)
	auroraBorealis := memory.DeezerArtist("Aurora Borealis", 30)

	got := pipeline(
		[][]core.SearchResult{{auroraLow}, {auroraHigh}, {auroraBorealis}},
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

func TestRankAsServed_CanonicalTopThree(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		groups    [][]core.SearchResult
		wantTitle string
	}{
		{
			name:  "humble surfaces the kendrick track despite a more popular same-name artist",
			query: "Humble",
			groups: [][]core.SearchResult{
				{memory.DeezerArtist("Humble", 90)},
				{memory.DeezerTrack("HUMBLE.", "Kendrick Lamar", 40)},
				{memory.DeezerAlbum("Humble", "Some Artist", 30)},
			},
			wantTitle: "HUMBLE.",
		},
		{
			name:  "drake the artist surfaces among many drake tracks",
			query: "Drake",
			groups: [][]core.SearchResult{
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
			groups: [][]core.SearchResult{
				{memory.DeezerArtist("Humble", 90)},
				{memory.DeezerTrack("HUMBLE.", "Kendrick Lamar", 40)},
				{memory.DeezerTrack("DNA.", "Kendrick Lamar", 55)},
			},
			wantTitle: "HUMBLE.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pipeline(tt.groups, norm(tt.query))
			inTopN(t, got, 3, tt.wantTitle)
		})
	}
}

func TestRank_ProvidersTopPickIsOneVoteThatCanLiftAResult(t *testing.T) {
	song := memory.DeezerTrack("Cochise", "Audioslave", 90)
	rapper := memory.Res(core.ResultKindArtist, "Cochise", "", core.ProviderSpotify, memory.WithAlsoOn(core.ProviderDeezer))

	songRank := map[core.Provider]int{core.ProviderDeezer: 0}
	rapperRank := map[core.Provider]int{core.ProviderSpotify: 50}

	base := rank([]shell.Entity{{Result: rapper, BestRank: rapperRank}, {Result: song, BestRank: songRank}}, "cochise")
	if len(base) != 2 || base[0].Kind != core.ResultKindTrack {
		t.Fatalf("baseline precondition: expected the Audioslave song first, got %v", memory.Titles(base))
	}

	got := rank([]shell.Entity{{Result: song, BestRank: songRank}, {Result: memory.With(rapper, memory.WithTopPick()), BestRank: rapperRank}}, "cochise")
	if len(got) != 2 || got[0].Kind != core.ResultKindArtist {
		t.Fatalf("ranking = %v, want the artist the top-pick vote lifted first", memory.Titles(got))
	}
}

func TestRank_ATopPickDoesNotTrumpAnExactTitleWhenItsWeightIsSmall(t *testing.T) {
	pick := memory.Track("Humble Beginnings Of A Long Story", "Kendrick Lamar", core.ProviderDeezer, memory.WithTopPick())
	exact := memory.DeezerTrack("Humble", "Someone", 50)
	votes := votesOf(t, map[string]float64{"relevance": 10, "top_pick": 1})

	got := shell.RankWith([]shell.Entity{ent(pick), ent(exact)}, "humble", shell.RankOptions{Votes: votes})

	if got[0].Subtitle != "Someone" {
		t.Fatalf("ranking = %v, want the exact title first, the top pick being one vote among others", memory.Subtitles(got))
	}
}

func TestRank_TopPickStillHasToShareAQueryWord(t *testing.T) {
	unrelated := memory.Res(core.ResultKindArtist, "Someone Else", "", core.ProviderSpotify, memory.WithTopPick())
	match := memory.DeezerTrack("Humble", "Kendrick Lamar", 10)

	got := rank([]shell.Entity{ent(unrelated), ent(match)}, "humble")
	if len(got) != 1 || got[0].Title != "Humble" {
		t.Fatalf("ranking = %v, want only the result that shares a query word", memory.Titles(got))
	}
}

func TestRank_ATrackPickDoesNotLiftItsArtistsOtherSongs(t *testing.T) {
	pick := memory.Track("Humble", "Kendrick Lamar", core.ProviderDeezer, memory.WithPopularity(10), memory.WithTopPick())
	exact := memory.DeezerTrack("Humble", "Someone", 50)
	sameArtist := memory.DeezerTrack("Humble Beginnings", "Kendrick Lamar", 99)

	got := rank([]shell.Entity{ent(sameArtist), ent(exact), ent(pick)}, "humble")

	if len(got) != 3 || got[0].Subtitle != "Kendrick Lamar" || got[1].Subtitle != "Someone" {
		t.Fatalf("ranking = %v by %v, want the pick, then the exact title, then the partial", memory.Titles(got), memory.Subtitles(got))
	}
}

func TestRank_ARankFeatureWithoutItsProviderChangesNothingForTheOthers(t *testing.T) {
	first := memory.DeezerTrack("Crazy", "First", 1)
	second := memory.DeezerTrack("Crazy", "Second", 1)
	entities := []shell.Entity{
		{Result: second, BestRank: map[core.Provider]int{core.ProviderDeezer: 5}},
		{Result: first, BestRank: map[core.Provider]int{core.ProviderDeezer: 0}},
	}
	votes := votesOf(t, map[string]float64{"rank:deezer": 1, "rank:spotify": 3})

	got := shell.RankWith(entities, "crazy", shell.RankOptions{Votes: votes})

	if got[0].Subtitle != "First" {
		t.Errorf("ranking = %v, want the better deezer rank first although no result has a spotify rank", memory.Subtitles(got))
	}
}

func TestRankByProviderOrder_PutsWhatProvidersAgreeIsFirstOnTop(t *testing.T) {
	deezer := []core.SearchResult{
		memory.DeezerTrack("Halo", "Beyoncé", 10),
		memory.DeezerArtist("Beyoncé", 99),
	}
	itunes := []core.SearchResult{
		memory.Track("Halo", "Beyoncé", core.ProviderITunes),
		memory.Track("Single Ladies", "Beyoncé", core.ProviderITunes),
	}

	got := shell.RankByProviderOrder([][]core.SearchResult{deezer, itunes}, memory.SyntheticMatcher())

	if len(got) != 3 || got[0].Title != "Halo" {
		t.Fatalf("ranking = %v, want the Halo both providers put first, then the rest", memory.Titles(got))
	}
}

func TestRankAsServed_KeepsTheArtistAProviderMatchedToAMisspelledQuery(t *testing.T) {
	providerAnswer := [][]core.SearchResult{{
		memory.DeezerArtist("Beyoncé", 95),
		memory.DeezerTrack("Halo", "Beyoncé", 90),
	}}

	got := pipeline(providerAnswer, norm("beyonse"))

	if len(got) == 0 || got[0].Title != "Beyoncé" {
		t.Fatalf("ranking for %q = %v, want the provider's Beyoncé first", "beyonse", memory.Titles(got))
	}
}

func TestVoteSlate_GivesTheEligibleResultsAndOneFeatureRowEach(t *testing.T) {
	relevant := memory.DeezerTrack("Humble", "Artist A", 50)
	noise := memory.DeezerTrack("Completely Different", "Other", 99)

	results, rows := shell.VoteSlate([][]core.SearchResult{{noise, relevant}}, "humble", memory.SyntheticMatcher())

	if len(results) != 1 || len(rows) != 1 || len(rows[0]) != core.VoteFeatureCount() {
		t.Fatalf("results = %v, rows = %v, want the gated slate with one full row", memory.Titles(results), rows)
	}
}
