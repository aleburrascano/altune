package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"altune/api/shared/music"
	"slices"
	"testing"
)

func ent(r domain.SearchResult) service.Entity {
	br := make(map[domain.Provider]int)
	for _, s := range r.Sources {
		br[s.Provider] = 0
	}
	return service.Entity{Result: r, BestRank: br}
}

func votesOf(t *testing.T, weights map[string]float64) domain.Votes {
	t.Helper()
	names := domain.VoteFeatureNames()
	w := make([]float64, len(names))
	for i, name := range names {
		w[i] = weights[name]
	}
	votes, err := domain.NewVotes(names, w)
	if err != nil {
		t.Fatal(err)
	}
	return votes
}

func rank(entities []service.Entity, queryNorm string) []domain.SearchResult {
	return service.RankWith(entities, queryNorm, service.RankOptions{Votes: memory.SyntheticVotes()})
}

func pipeline(groups [][]domain.SearchResult, queryNorm string) []domain.SearchResult {
	return service.RankAsServed(groups, queryNorm, service.RankOptions{Votes: memory.SyntheticVotes()})
}

func TestRankAsServed_StoredRelevanceRanksAsTheQueryDoesAndNeedsNoQueryText(t *testing.T) {
	groups := [][]domain.SearchResult{
		{memory.DeezerTrack("Humble Beginnings", "Artist B", 99), memory.DeezerTrack("Humble", "Artist A", 10), memory.DeezerTrack("Other", "Artist C", 50)},
		{memory.TrackFrom(domain.ProviderSpotify, "s1", "Humble", "Artist A")},
	}
	byQuery := service.RankAsServed(groups, "humble", service.RankOptions{Votes: memory.SyntheticVotes()})

	stored := service.RankAsServed(groups, "", service.RankOptions{Votes: memory.SyntheticVotes(), Relevance: domain.RelevanceOf("humble", groups)})

	if len(stored) == 0 || len(stored) != len(byQuery) {
		t.Fatalf("stored ranking has %d results, the query ranking %d", len(stored), len(byQuery))
	}
	for i := range stored {
		if domain.ResultSignature(stored[i]) != domain.ResultSignature(byQuery[i]) {
			t.Errorf("position %d: stored relevance gives %q, the query gives %q", i, stored[i].Title, byQuery[i].Title)
		}
	}
}

func multiProviderSlate() [][]domain.SearchResult {
	deezer := memory.NewResult(domain.ResultKindTrack, "Humble", memory.WithSubtitle("Artist A"),
		memory.WithISRCCode("USAAA2600001"), memory.WithSource(domain.ProviderDeezer, "d1", ""))
	spotify := memory.NewResult(domain.ResultKindTrack, "Humble Remastered Edition", memory.WithSubtitle("Artist A"),
		memory.WithISRCCode("USAAA2600001"), memory.WithSource(domain.ProviderSpotify, "s1", ""))
	other := memory.NewResult(domain.ResultKindTrack, "Humble Beginnings", memory.WithSubtitle("Artist B"),
		memory.WithISRCCode("USBBB2600002"), memory.WithSource(domain.ProviderSpotify, "s2", ""))
	unrelated := memory.NewResult(domain.ResultKindTrack, "Other Song", memory.WithSubtitle("Artist C"),
		memory.WithISRCCode("USCCC2600003"), memory.WithSource(domain.ProviderDeezer, "d3", ""))
	return [][]domain.SearchResult{{deezer, unrelated}, {spotify, other}}
}

func TestVoteSlate_TheRelevanceTheFitSeesForEachEntityIsWhatServingUses(t *testing.T) {
	groups := multiProviderSlate()
	stored := domain.RelevanceOf("humble", groups)
	relevanceColumn := slices.Index(domain.VoteFeatureNames(), "relevance")

	servedResults, servedRows := service.VoteSlate(groups, "humble", memory.SyntheticMatcher())
	fitResults, fitRows := service.VoteSlateStored(groups, stored, memory.SyntheticMatcher())

	if len(servedResults) != 2 || len(fitResults) != len(servedResults) {
		t.Fatalf("served %v, fit %v, want the two eligible entities in both: the merged Humble and Humble Beginnings", memory.Titles(servedResults), memory.Titles(fitResults))
	}
	for i := range servedResults {
		if servedRows[i][relevanceColumn] != fitRows[i][relevanceColumn] || domain.ResultSignature(servedResults[i]) != domain.ResultSignature(fitResults[i]) {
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
	opts := service.RankOptions{Matcher: memory.SyntheticMatcher(), Votes: memory.SyntheticVotes()}
	live := service.RankAsServed(groups, "humble", opts)
	opts.Relevance = domain.RelevanceOf("humble", groups)

	fit := service.RankAsServed(groups, "", opts)

	if len(live) == 0 || len(live) != len(fit) {
		t.Fatalf("live %v, fit %v", memory.Titles(live), memory.Titles(fit))
	}
	for i := range live {
		if domain.ResultSignature(live[i]) != domain.ResultSignature(fit[i]) {
			t.Errorf("position %d: live %q, from stored relevance %q", i, live[i].Title, fit[i].Title)
		}
	}
}

func TestRank_ExactTitleOutranksPartial(t *testing.T) {
	exact := memory.DeezerTrack("Humble", "Artist A", 10)
	partial := memory.DeezerTrack("Humble Beginnings", "Artist B", 99)

	got := rank([]service.Entity{ent(partial), ent(exact)}, "humble")

	if len(got) == 0 || got[0].Title != "Humble" {
		t.Fatalf("ranking = %v, want exact 'Humble' first", memory.Titles(got))
	}
}

func TestRank_DashVariantOutranksParenForRemasterQuery(t *testing.T) {
	dash := memory.DeezerTrack("Big Poppa - 2005 Remaster", "The Notorious B.I.G.", 50)
	paren := memory.DeezerTrack("Big Poppa (2007 Remaster)", "The Notorious B.I.G.", 99)

	got := rank([]service.Entity{ent(paren), ent(dash)}, "big poppa 2005 remaster")

	if len(got) == 0 || got[0].Title != "Big Poppa - 2005 Remaster" {
		t.Fatalf("ranking = %v, want the dash-form variant first", memory.Titles(got))
	}
}

func TestRank_SharesQueryWordGate(t *testing.T) {
	relevant := memory.DeezerTrack("Humble", "Artist A", 50)
	noise := memory.DeezerTrack("Completely Different", "Other", 99)

	got := rank([]service.Entity{ent(noise), ent(relevant)}, "humble")

	if len(got) != 1 || got[0].Title != "Humble" {
		t.Fatalf("expected only the relevant result, got %v", memory.Titles(got))
	}
}

func TestRank_SingleCharQueryIsNotGatedOut(t *testing.T) {
	artist := memory.DeezerTrack("U", "U", 50)

	got := rank([]service.Entity{ent(artist)}, "u")

	if len(got) != 1 {
		t.Fatalf("single-char query gated out every result, got %v", memory.Titles(got))
	}
}

func TestRank_BrowseableSourceGate(t *testing.T) {
	itunesAlbum := memory.Res(domain.ResultKindAlbum, "Humble", "Artist A", domain.ProviderITunes, memory.WithPopularity(99))
	trk := memory.DeezerTrack("Humble", "Artist A", 10)

	got := rank([]service.Entity{ent(itunesAlbum), ent(trk)}, "humble")

	if len(got) != 1 || got[0].Kind != domain.ResultKindTrack {
		t.Fatalf("expected the album dropped (no Deezer source), got %v", memory.Titles(got))
	}
}

func TestRank_AResultSeveralProvidersReturnOutranksTheSameResultFromOne(t *testing.T) {
	single := memory.DeezerTrack("Crazy", "Artist A", 50)

	multi := memory.DeezerTrack("Crazy", "Artist A", 50)
	multi.Sources = append(multi.Sources, domain.ProviderLink{
		Provider: domain.ProviderITunes, ExternalID: "x", URL: "https://x",
	})
	multiEntity := service.Entity{
		Result:   multi,
		BestRank: map[domain.Provider]int{domain.ProviderDeezer: 0, domain.ProviderITunes: 0},
	}

	got := rank([]service.Entity{ent(single), multiEntity}, "crazy")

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
			name: "single-source soundcloud, no identity is a tail",
			r:    memory.Track("che rest in bass encore type beat", "prodguy", domain.ProviderSoundCloud),
			want: true,
		},
		{
			name: "single-source spotify, no identity is not",
			r:    memory.Track("Intro", "che rest in bass", domain.ProviderSpotify),
			want: false,
		},
		{
			name: "single-source soundcloud but carries album is not",
			r:    memory.Track("Real Song", "Artist", domain.ProviderSoundCloud, memory.WithAlbum("Real Album")),
			want: false,
		},
		{
			name: "single-source soundcloud but carries isrc is not",
			r:    memory.Track("Real Song", "Artist", domain.ProviderSoundCloud, memory.WithISRCCode("US1234567890")),
			want: false,
		},
		{
			name: "single-source deezer is not",
			r:    memory.Track("Real Song", "Artist", domain.ProviderDeezer),
			want: false,
		},
		{
			name: "single-source itunes is not",
			r:    memory.Track("Real Song", "Artist", domain.ProviderITunes),
			want: false,
		},
		{
			name: "multi-source soundcloud+deezer is not",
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

func TestRank_TheTailFeatureIsAVoteTheWeightsDecide(t *testing.T) {
	junk := memory.Track("Crazy", "uploader", domain.ProviderSoundCloud)
	clean := memory.DeezerTrack("Crazy", "Gnarls Barkley", 50)
	entities := []service.Entity{ent(junk), ent(clean)}
	opts := func(tail float64) service.RankOptions {
		return service.RankOptions{Votes: votesOf(t, map[string]float64{"relevance": 1, "low_confidence_tail": tail})}
	}

	if got := service.RankWith(entities, "crazy", opts(0)); got[0].Subtitle != "Gnarls Barkley" {
		t.Fatalf("with no tail weight the name tie-break gives %v, want Gnarls Barkley first", memory.Subtitles(got))
	}
	if got := service.RankWith(entities, "crazy", opts(-1)); got[0].Subtitle != "Gnarls Barkley" || got[1].Subtitle != "uploader" {
		t.Errorf("with a negative tail weight: %v, want the tail result last", memory.Subtitles(got))
	}
	if got := service.RankWith(entities, "crazy", opts(1)); got[0].Subtitle != "uploader" {
		t.Errorf("with a positive tail weight: %v, want the tail result first, since the weights decide", memory.Subtitles(got))
	}
}

func TestRank_WithoutFittedVotesEverythingTiesAndTheNameDecides(t *testing.T) {
	a := memory.DeezerTrack("Crazy", "B Artist", 50)
	b := memory.DeezerTrack("Crazy", "A Artist", 50)

	got := service.RankWith([]service.Entity{ent(a), ent(b)}, "crazy", service.RankOptions{})

	if got[0].Subtitle != "A Artist" {
		t.Errorf("ranking = %v, want subtitle order when no vote is cast", memory.Subtitles(got))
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

func TestRankAsServed_GateDominatesPopularity(t *testing.T) {
	itunesOnlyAlbum := memory.Res(domain.ResultKindAlbum, "Mirage", "Some Artist", domain.ProviderITunes, memory.WithPopularity(1_000_000))
	deezerTrack := memory.DeezerTrack("Mirage", "Some Artist", 10)

	got := pipeline([][]domain.SearchResult{{itunesOnlyAlbum}, {deezerTrack}}, norm("Mirage"))

	if len(got) == 0 {
		t.Fatalf("expected the browseable track to survive, got empty")
	}
	for _, r := range got {
		if r.Kind == domain.ResultKindAlbum {
			t.Fatalf("non-browseable album leaked into results despite the gate: %v", memory.Titles(got))
		}
	}
}

func TestRankAsServed_NoKindFavoritism(t *testing.T) {
	albumFirst := memory.DeezerAlbum("Echo", "Band", 50)
	trackSecond := memory.DeezerTrack("Echo", "Band", 50)

	got := pipeline([][]domain.SearchResult{{albumFirst, trackSecond}}, norm("Echo"))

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

func TestRankAsServed_KeepsProviderOrderForOneArtist(t *testing.T) {
	in := []domain.SearchResult{
		memory.DeezerTrack("Song A", "Solo", 90),
		memory.DeezerTrack("Song B", "Solo", 80),
		memory.DeezerTrack("Song C", "Solo", 70),
		memory.DeezerTrack("Song D", "Solo", 60),
		memory.DeezerTrack("Song E", "Solo", 50),
	}
	got := pipeline([][]domain.SearchResult{in}, norm("Solo"))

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

func TestRankAsServed_CanonicalTopThree(t *testing.T) {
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
			got := pipeline(tt.groups, norm(tt.query))
			inTopN(t, got, 3, tt.wantTitle)
		})
	}
}

func TestRank_ProvidersTopPickIsOneVoteThatCanLiftAResult(t *testing.T) {
	song := memory.DeezerTrack("Cochise", "Audioslave", 90)
	rapper := memory.Res(domain.ResultKindArtist, "Cochise", "", domain.ProviderSpotify, memory.WithAlsoOn(domain.ProviderDeezer))

	songRank := map[domain.Provider]int{domain.ProviderDeezer: 0}
	rapperRank := map[domain.Provider]int{domain.ProviderSpotify: 50}

	base := rank([]service.Entity{{Result: rapper, BestRank: rapperRank}, {Result: song, BestRank: songRank}}, "cochise")
	if len(base) != 2 || base[0].Kind != domain.ResultKindTrack {
		t.Fatalf("baseline precondition: expected the Audioslave song first, got %v", memory.Titles(base))
	}

	got := rank([]service.Entity{{Result: song, BestRank: songRank}, {Result: memory.With(rapper, memory.WithTopPick()), BestRank: rapperRank}}, "cochise")
	if len(got) != 2 || got[0].Kind != domain.ResultKindArtist {
		t.Fatalf("ranking = %v, want the artist the top-pick vote lifted first", memory.Titles(got))
	}
}

func TestRank_ATopPickDoesNotTrumpAnExactTitleWhenItsWeightIsSmall(t *testing.T) {
	pick := memory.Track("Humble Beginnings Of A Long Story", "Kendrick Lamar", domain.ProviderDeezer, memory.WithTopPick())
	exact := memory.DeezerTrack("Humble", "Someone", 50)
	votes := votesOf(t, map[string]float64{"relevance": 10, "top_pick": 1})

	got := service.RankWith([]service.Entity{ent(pick), ent(exact)}, "humble", service.RankOptions{Votes: votes})

	if got[0].Subtitle != "Someone" {
		t.Fatalf("ranking = %v, want the exact title first, the top pick being one vote among others", memory.Subtitles(got))
	}
}

func TestRank_TopPickStillHasToShareAQueryWord(t *testing.T) {
	unrelated := memory.Res(domain.ResultKindArtist, "Someone Else", "", domain.ProviderSpotify, memory.WithTopPick())
	match := memory.DeezerTrack("Humble", "Kendrick Lamar", 10)

	got := rank([]service.Entity{ent(unrelated), ent(match)}, "humble")
	if len(got) != 1 || got[0].Title != "Humble" {
		t.Fatalf("ranking = %v, want only the result that shares a query word", memory.Titles(got))
	}
}

func TestRank_ATrackPickDoesNotLiftItsArtistsOtherSongs(t *testing.T) {
	pick := memory.Track("Humble", "Kendrick Lamar", domain.ProviderDeezer, memory.WithPopularity(10), memory.WithTopPick())
	exact := memory.DeezerTrack("Humble", "Someone", 50)
	sameArtist := memory.DeezerTrack("Humble Beginnings", "Kendrick Lamar", 99)

	got := rank([]service.Entity{ent(sameArtist), ent(exact), ent(pick)}, "humble")

	if len(got) != 3 || got[0].Subtitle != "Kendrick Lamar" || got[1].Subtitle != "Someone" {
		t.Fatalf("ranking = %v by %v, want the pick, then the exact title, then the partial", memory.Titles(got), memory.Subtitles(got))
	}
}

func TestRank_ARankFeatureWithoutItsProviderChangesNothingForTheOthers(t *testing.T) {
	first := memory.DeezerTrack("Crazy", "First", 1)
	second := memory.DeezerTrack("Crazy", "Second", 1)
	entities := []service.Entity{
		{Result: second, BestRank: map[domain.Provider]int{domain.ProviderDeezer: 5}},
		{Result: first, BestRank: map[domain.Provider]int{domain.ProviderDeezer: 0}},
	}
	votes := votesOf(t, map[string]float64{"rank:deezer": 1, "rank:spotify": 3})

	got := service.RankWith(entities, "crazy", service.RankOptions{Votes: votes})

	if got[0].Subtitle != "First" {
		t.Errorf("ranking = %v, want the better deezer rank first although no result has a spotify rank", memory.Subtitles(got))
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

	got := service.RankByProviderOrder([][]domain.SearchResult{deezer, itunes}, memory.SyntheticMatcher())

	if len(got) != 3 || got[0].Title != "Halo" {
		t.Fatalf("ranking = %v, want the Halo both providers put first, then the rest", memory.Titles(got))
	}
}

func TestRankAsServed_KeepsTheArtistAProviderMatchedToAMisspelledQuery(t *testing.T) {
	providerAnswer := [][]domain.SearchResult{{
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

	results, rows := service.VoteSlate([][]domain.SearchResult{{noise, relevant}}, "humble", memory.SyntheticMatcher())

	if len(results) != 1 || len(rows) != 1 || len(rows[0]) != domain.VoteFeatureCount() {
		t.Fatalf("results = %v, rows = %v, want the gated slate with one full row", memory.Titles(results), rows)
	}
}
