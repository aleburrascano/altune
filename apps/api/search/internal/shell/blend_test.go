package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	"fmt"
	"testing"
)

func result(kind core.ResultKind, title string) core.SearchResult {
	return memory.NewResult(kind, title, memory.WithSignature(title))
}

func TestBuildBlendedSlate_EmptyResults(t *testing.T) {
	slate := shell.BuildBlendedSlate(nil, nil)

	if slate.TopResult != nil {
		t.Errorf("TopResult = %v, want nil", slate.TopResult)
	}
	if len(slate.Sections) != 0 {
		t.Errorf("Sections = %d, want 0", len(slate.Sections))
	}
}

func TestBuildBlendedSlate_TopResultExcludedFromItsSection(t *testing.T) {
	results := []core.SearchResult{
		result(core.ResultKindTrack, "top"),
		result(core.ResultKindTrack, "second"),
	}

	slate := shell.BuildBlendedSlate(results, results)

	if slate.TopResult == nil || slate.TopResult.Title != "top" {
		t.Fatalf("TopResult = %v, want title 'top'", slate.TopResult)
	}
	if len(slate.Sections) != 1 {
		t.Fatalf("Sections = %d, want 1", len(slate.Sections))
	}
	if len(slate.Sections[0].Items) != 1 || slate.Sections[0].Items[0].Title != "second" {
		t.Errorf("section items = %v, want only 'second'", slate.Sections[0].Items)
	}
}

func TestBuildBlendedSlate_SectionOrderFollowsStrongestMember(t *testing.T) {
	results := []core.SearchResult{
		result(core.ResultKindTrack, "t1"),
		result(core.ResultKindArtist, "a1"),
		result(core.ResultKindAlbum, "al1"),
		result(core.ResultKindArtist, "a2"),
	}

	slate := shell.BuildBlendedSlate(results, results)

	want := []core.ResultKind{core.ResultKindArtist, core.ResultKindAlbum}
	if len(slate.Sections) != len(want) {
		t.Fatalf("Sections = %d, want %d (track section is empty after the top result)", len(slate.Sections), len(want))
	}
	for i, kind := range want {
		if slate.Sections[i].Kind != kind {
			t.Errorf("section[%d].Kind = %s, want %s", i, slate.Sections[i].Kind, kind)
		}
	}
}

func TestBuildBlendedSlate_CapsEachSection(t *testing.T) {
	results := []core.SearchResult{result(core.ResultKindArtist, "artist")}
	for i := 0; i < shell.SectionCap+5; i++ {
		results = append(results, result(core.ResultKindTrack, fmt.Sprintf("track-%d", i)))
	}

	slate := shell.BuildBlendedSlate(results, results)

	for _, section := range slate.Sections {
		if len(section.Items) > shell.SectionCap {
			t.Errorf("section %s has %d items, want at most %d", section.Kind, len(section.Items), shell.SectionCap)
		}
	}
}

func TestBuildBlendedSlate_SectionsSpanTheFullSlate(t *testing.T) {
	page := []core.SearchResult{result(core.ResultKindArtist, "top")}
	all := []core.SearchResult{result(core.ResultKindArtist, "top")}
	for i := 0; i < 6; i++ {
		all = append(all, result(core.ResultKindTrack, fmt.Sprintf("beyond-page-%d", i)))
	}

	slate := shell.BuildBlendedSlate(page, all)

	if len(slate.Sections) != 1 {
		t.Fatalf("Sections = %d, want 1", len(slate.Sections))
	}
	if len(slate.Sections[0].Items) != 6 {
		t.Errorf("section items = %d, want 6 drawn from beyond the first page", len(slate.Sections[0].Items))
	}
}

func TestBuildBlendedSlate_TopResultComesFromTheRenderedPage(t *testing.T) {
	page := []core.SearchResult{result(core.ResultKindTrack, "shuffled-to-front")}
	all := []core.SearchResult{
		result(core.ResultKindArtist, "ranked-first"),
		result(core.ResultKindTrack, "shuffled-to-front"),
	}

	slate := shell.BuildBlendedSlate(page, all)

	if slate.TopResult == nil || slate.TopResult.Title != "shuffled-to-front" {
		t.Fatalf("TopResult = %v, want the first item the user actually sees", slate.TopResult)
	}
	for _, section := range slate.Sections {
		for _, item := range section.Items {
			if item.Title == "shuffled-to-front" {
				t.Error("top result must not repeat inside its own section")
			}
		}
	}
}
