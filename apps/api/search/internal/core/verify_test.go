package core_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"fmt"
	"testing"
)

func verifyGroup(provider core.Provider, titles ...string) core.ReleaseGroup {
	rs := make([]core.SearchResult, len(titles))
	for i, t := range titles {
		rs[i] = memory.NewResult(
			core.ResultKindAlbum,
			t,
			memory.WithSources([]core.ProviderLink{{Provider: provider, ExternalID: "x"}}),
		)
	}
	return core.ReleaseGroup{Releases: rs, IDVerified: true}
}

func numberedTitles(prefix string, n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = fmt.Sprintf("%s %d", prefix, i)
	}
	return out
}

func TestFilterGroupsByMBAnchor_dropsMisbridgedProvider(t *testing.T) {
	rapperTitles := numberedTitles("rap", 35)
	mb := core.NormalizeTitleSet(rapperTitles)

	apple := verifyGroup(core.ProviderAppleMusic, rapperTitles[:20]...)
	soulTitles := append(numberedTitles("soul", 63), rapperTitles[0], rapperTitles[1], rapperTitles[2])
	deezer := verifyGroup(core.ProviderDeezer, soulTitles...)

	got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{apple, deezer})

	if len(got) != 1 {
		t.Fatalf("kept %d groups, want 1 (apple kept, mis-bridged soul deezer dropped)", len(got))
	}
	if got[0].Releases[0].Sources[0].Provider != core.ProviderAppleMusic {
		t.Errorf("kept the wrong group: %v", got[0].Releases[0].Sources[0].Provider)
	}
}

func TestFilterGroupsByMBAnchor_keepsSmallMatchingProvider(t *testing.T) {
	mb := core.NormalizeTitleSet(numberedTitles("rap", 30))
	sc := verifyGroup(core.ProviderSoundCloud, "rap 0", "rap 1", "rap 2", "sc exclusive")
	got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{sc})
	if len(got) != 1 {
		t.Errorf("dropped a small provider whose catalogue matches MB: %d kept", len(got))
	}
}

func TestFilterGroupsByMBAnchor_tooFewTitlesKept(t *testing.T) {
	mb := core.NormalizeTitleSet(numberedTitles("rap", 30))
	small := verifyGroup(core.ProviderDeezer, "unknown a", "unknown b")
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{small}); len(got) != 1 {
		t.Errorf("dropped a group too small to judge (%d kept)", len(got))
	}
}

func TestFilterGroupsByMBAnchor_weakAnchorKeepsAll(t *testing.T) {
	mb := core.NormalizeTitleSet([]string{"a", "b"})
	deezer := verifyGroup(core.ProviderDeezer, numberedTitles("soul", 50)...)
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{deezer}); len(got) != 1 {
		t.Errorf("dropped a group despite MB being too weak to anchor (%d kept)", len(got))
	}
}

func TestFilterGroupsByMBAnchor_anchorCredibilityBoundary(t *testing.T) {
	misfit := verifyGroup(core.ProviderDeezer, "w", "x", "y", "z")

	weak := core.NormalizeTitleSet(numberedTitles("rap", 4))
	if got := core.FilterGroupsByMBAnchor(weak, []core.ReleaseGroup{misfit}); len(got) != 1 {
		t.Errorf("4 MB titles: kept %d, want 1 (anchor below minimum verifies nothing)", len(got))
	}

	credible := core.NormalizeTitleSet(numberedTitles("rap", 5))
	if got := core.FilterGroupsByMBAnchor(credible, []core.ReleaseGroup{misfit}); len(got) != 0 {
		t.Errorf("5 MB titles: kept %d, want 0 (anchor exactly at minimum verifies)", len(got))
	}
}

func TestGroupMatchesAnchor_providerSizeBoundary(t *testing.T) {
	mb := core.NormalizeTitleSet(numberedTitles("rap", 10))
	three := verifyGroup(core.ProviderDeezer, "a", "b", "c")
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{three}); len(got) != 1 {
		t.Errorf("3 titles: kept %d, want 1 (too few to judge)", len(got))
	}
	four := verifyGroup(core.ProviderDeezer, "a", "b", "c", "d")
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{four}); len(got) != 0 {
		t.Errorf("4 titles: kept %d, want 0 (exactly at the judging minimum)", len(got))
	}
}

func TestGroupMatchesAnchor_overlapBoundary(t *testing.T) {
	mb := core.NormalizeTitleSet(numberedTitles("rap", 40))
	titles := append(numberedTitles("own", 16), "rap 0", "rap 1", "rap 2", "rap 3")
	overlap4 := verifyGroup(core.ProviderDeezer, titles...)
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{overlap4}); len(got) != 1 {
		t.Errorf("overlap exactly 4: kept %d, want 1", len(got))
	}
	titles3 := append(numberedTitles("own", 17), "rap 0", "rap 1", "rap 2")
	overlap3 := verifyGroup(core.ProviderDeezer, titles3...)
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{overlap3}); len(got) != 0 {
		t.Errorf("overlap 3 / ratio 0.15: kept %d, want 0", len(got))
	}
}

func TestGroupMatchesAnchor_ratioExactlyAtQuarter(t *testing.T) {
	mb := core.NormalizeTitleSet(numberedTitles("rap", 10))
	titles := append(numberedTitles("own", 6), "rap 0", "rap 1")
	quarter := verifyGroup(core.ProviderDeezer, titles...)
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{quarter}); len(got) != 1 {
		t.Errorf("ratio exactly 0.25: kept %d, want 1 (inclusive boundary)", len(got))
	}
	titles9 := append(numberedTitles("own", 7), "rap 0", "rap 1")
	below := verifyGroup(core.ProviderDeezer, titles9...)
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{below}); len(got) != 0 {
		t.Errorf("ratio just below 0.25: kept %d, want 0", len(got))
	}
}

func TestGroupMatchesAnchor_duplicateTitlesCountOnce(t *testing.T) {
	mb := core.NormalizeTitleSet(numberedTitles("rap", 10))
	dup := verifyGroup(core.ProviderDeezer, "a", "a", "a", "a", "b", "c")
	if got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{dup}); len(got) != 1 {
		t.Errorf("duplicated titles: kept %d, want 1 (3 distinct titles — too few to judge)", len(got))
	}
}

func TestMatchesAnchor_emptyTitleSetMatchesNothing(t *testing.T) {
	g := verifyGroup(core.ProviderDeezer, "a one", "b two", "c three", "d four")
	if core.MatchesAnchor(g, core.NormalizeTitleSet(nil)) {
		t.Error("a group with enough titles matched an empty anchor set")
	}
}

func TestMatchesAnchor_singleSharedTitle(t *testing.T) {
	mb := core.NormalizeTitleSet([]string{"shared"})
	tests := []struct {
		name   string
		titles []string
		want   bool
	}{
		{"one of four meets the ratio floor", []string{"shared", "x two", "y three", "z four"}, true},
		{"one of five falls under the ratio floor", []string{"shared", "x two", "y three", "z four", "w five"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := core.MatchesAnchor(verifyGroup(core.ProviderDeezer, tt.titles...), mb); got != tt.want {
				t.Errorf("MatchesAnchor = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMatchesAnchor_caseAndPunctuationStillMatch(t *testing.T) {
	mb := core.NormalizeTitleSet([]string{"night drive", "blue hour", "high tide", "paper moon"})
	g := verifyGroup(core.ProviderDeezer, "Night Drive!", "BLUE HOUR", "High-Tide", "Paper Moon?")
	if !core.MatchesAnchor(g, mb) {
		t.Error("titles differing only in case and punctuation did not match")
	}
}

func TestFilterGroupsByMBAnchor_mixedPageKeepsOnlyOverlappingReleases(t *testing.T) {
	rapper := numberedTitles("rap", 35)
	mb := core.NormalizeTitleSet(rapper)
	mixed := append(numberedTitles("other che", 63), rapper[:4]...)

	got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{verifyGroup(core.ProviderDeezer, mixed...)})

	if len(got) != 1 {
		t.Fatalf("kept %d groups, want 1", len(got))
	}
	if len(got[0].Releases) != 4 {
		t.Fatalf("kept %d releases, want the 4 overlapping", len(got[0].Releases))
	}
	for _, r := range got[0].Releases {
		if !mb[music.NormalizeForMatch(r.Title)] {
			t.Errorf("kept non-MB release %q", r.Title)
		}
	}
}

func TestFilterGroupsByMBAnchor_highRatioGroupKeepsItsExtras(t *testing.T) {
	rapper := numberedTitles("rap", 35)
	mb := core.NormalizeTitleSet(rapper)
	group := append(numberedTitles("deezer only", 2), rapper[:6]...)

	got := core.FilterGroupsByMBAnchor(mb, []core.ReleaseGroup{verifyGroup(core.ProviderDeezer, group...)})

	if len(got) != 1 || len(got[0].Releases) != 8 {
		t.Fatalf("a group at or above the ratio must stay whole, got %d groups", len(got))
	}
}

func trackGroup(provider core.Provider, album string, titles ...string) core.ReleaseGroup {
	g := verifyGroup(provider, titles...)
	for i := range g.Releases {
		g.Releases[i].Kind = core.ResultKindTrack
		g.Releases[i].Album = album
	}
	return g
}

func TestFilterMixedPageTracks(t *testing.T) {
	mbTitles := numberedTitles("che", 30)
	mb := core.NormalizeTitleSet(mbTitles)
	mixedAlbums := append(numberedTitles("other", 20), mbTitles[:4]...)
	cleanAlbums := mbTitles[:10]

	titlesOf := func(gs []core.ReleaseGroup) []string {
		out := []string{}
		for _, g := range gs {
			for _, r := range g.Releases {
				out = append(out, r.Title)
			}
		}
		return out
	}
	tests := []struct {
		name        string
		deezerPage  []string
		deezerTrack core.ReleaseGroup
		apple       core.ReleaseGroup
		want        []string
	}{
		{"mixed page drops deezer-only tracks", mixedAlbums, trackGroup(core.ProviderDeezer, "other 1", "wtf", "hugo"), trackGroup(core.ProviderAppleMusic, "che 1"), []string{}},
		{"mixed page keeps tracks another provider lists", mixedAlbums, trackGroup(core.ProviderDeezer, "other 1", "wtf", "hugo"), trackGroup(core.ProviderAppleMusic, "che 1", "hugo"), []string{"hugo", "hugo"}},
		{"mixed page keeps tracks on an MB-confirmed release", mixedAlbums, trackGroup(core.ProviderDeezer, "che 2", "real song"), trackGroup(core.ProviderAppleMusic, "che 1"), []string{"real song"}},
		{"ratio-passing page keeps all tracks", cleanAlbums, trackGroup(core.ProviderDeezer, "other 1", "wtf", "hugo"), trackGroup(core.ProviderAppleMusic, "che 1"), []string{"wtf", "hugo"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			albums := []core.ReleaseGroup{verifyGroup(core.ProviderDeezer, tc.deezerPage...)}
			got := titlesOf(core.FilterMixedPageTracks(mb, albums, []core.ReleaseGroup{tc.deezerTrack, tc.apple}))
			if fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Errorf("kept %v, want %v", got, tc.want)
			}
		})
	}
}
