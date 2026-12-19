package core_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"testing"
)

func cohesionRelease(title string, providers ...core.Provider) core.MergedRelease {
	ps := make(map[core.Provider]bool, len(providers))
	for _, p := range providers {
		ps[p] = true
	}
	return core.MergedRelease{Result: memory.NewResult(0, title), Providers: ps}
}

func hasTitle(rs []core.MergedRelease, title string) bool {
	for _, r := range rs {
		if r.Result.Title == title {
			return true
		}
	}
	return false
}

func TestFilterCohesive_dropsMisbridgedIsland(t *testing.T) {
	releases := []core.MergedRelease{
		cohesionRelease("REST IN BASS", core.ProviderAppleMusic, core.ProviderSoundCloud, core.ProviderMusicBrainz),
		cohesionRelease("Fully Loaded", core.ProviderAppleMusic, core.ProviderSoundCloud, core.ProviderMusicBrainz),
		cohesionRelease("Baddest", core.ProviderDeezer, core.ProviderITunes),
		cohesionRelease("Ternobl", core.ProviderDeezer),
		cohesionRelease("Por Siempre", core.ProviderDeezer),
		cohesionRelease("Nafi", core.ProviderDeezer),
	}

	got := core.FilterCohesive(releases)

	if !hasTitle(got, "REST IN BASS") || !hasTitle(got, "Fully Loaded") {
		t.Error("dropped a corroborated rapper release")
	}
	if hasTitle(got, "Ternobl") || hasTitle(got, "Por Siempre") || hasTitle(got, "Nafi") {
		t.Errorf("kept a mis-bridged soul-island single: %+v", got)
	}
}

func TestFilterCohesive_keepsCoreProviderExclusiveDropsIsland(t *testing.T) {
	releases := []core.MergedRelease{
		cohesionRelease("Shared A", core.ProviderDeezer, core.ProviderSoundCloud),
		cohesionRelease("Shared B", core.ProviderDeezer, core.ProviderSoundCloud),
		cohesionRelease("SC Exclusive", core.ProviderSoundCloud),
		cohesionRelease("Island", core.ProviderTheAudioDB),
	}
	got := core.FilterCohesive(releases)
	if !hasTitle(got, "SC Exclusive") {
		t.Error("dropped a real SC-exclusive though SoundCloud is in the core component")
	}
	if hasTitle(got, "Island") {
		t.Error("kept a disconnected island release")
	}
}

func TestFilterCohesive_equalComponentsTieBreakDeterministic(t *testing.T) {
	releases := []core.MergedRelease{
		cohesionRelease("A1", core.ProviderDeezer, core.ProviderITunes),
		cohesionRelease("A2", core.ProviderDeezer, core.ProviderITunes),
		cohesionRelease("B1", core.ProviderSoundCloud, core.ProviderTheAudioDB),
		cohesionRelease("B2", core.ProviderSoundCloud, core.ProviderTheAudioDB),
	}
	for i := 0; i < 25; i++ {
		got := core.FilterCohesive(releases)
		if !hasTitle(got, "A1") || !hasTitle(got, "A2") || hasTitle(got, "B1") || hasTitle(got, "B2") {
			t.Fatalf("run %d: kept %+v, want the deezer/itunes component every run", i, got)
		}
	}
}

func TestFilterCohesive_noCorroborationKeepsAll(t *testing.T) {
	releases := []core.MergedRelease{
		cohesionRelease("A", core.ProviderDeezer),
		cohesionRelease("B", core.ProviderDeezer),
		cohesionRelease("C", core.ProviderDeezer),
	}
	if got := core.FilterCohesive(releases); len(got) != 3 {
		t.Errorf("kept %d, want 3 (no corroboration signal → keep all)", len(got))
	}
}

func TestFilterCohesive_singleSharedTitleDoesNotConnect(t *testing.T) {
	releases := []core.MergedRelease{
		cohesionRelease("Collision", core.ProviderDeezer, core.ProviderSoundCloud),
		cohesionRelease("D only", core.ProviderDeezer),
		cohesionRelease("SC only", core.ProviderSoundCloud),
	}
	if got := core.FilterCohesive(releases); len(got) != 3 {
		t.Errorf("kept %d, want 3 (one shared title is below the ≥2 edge threshold → no fracture asserted)", len(got))
	}
}
