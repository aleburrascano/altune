package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"reflect"
	"testing"
)

func TestNewResult_ADefaultResultCarriesOnlyItsKindAndTitle(t *testing.T) {
	got := memory.NewResult(core.ResultKindTrack, "Humble")

	if got.Kind != core.ResultKindTrack || got.Title != "Humble" {
		t.Errorf("result = %+v, want a track titled Humble", got)
	}
	if got.Subtitle != "" || len(got.Sources) != 0 || got.Signature != "" || !reflect.ValueOf(got.Extras).IsZero() {
		t.Errorf("result = %+v, want no other field set", got)
	}
}

func TestNewResult_OptionsSetTheirFieldsAndSourcesAccumulate(t *testing.T) {
	extras := core.Extras{Source: "library"}

	got := memory.NewResult(core.ResultKindAlbum, "DAMN.",
		memory.WithSubtitle("Kendrick Lamar"),
		memory.WithSource(core.ProviderDeezer, "d1", "https://deezer.com/d1"),
		memory.WithSource(core.ProviderSpotify, "s1", ""),
		memory.WithConfidence(core.ConfidenceLow),
		memory.WithSignature("damn"),
		memory.WithExtras(extras),
	)

	if got.Subtitle != "Kendrick Lamar" || got.Signature != "damn" || got.Confidence != core.ConfidenceLow {
		t.Errorf("result = %+v, want the subtitle, signature and confidence set", got)
	}
	if len(got.Sources) != 2 || got.Sources[0].ExternalID != "d1" || got.Sources[0].URL != "https://deezer.com/d1" || got.Sources[1].Provider != core.ProviderSpotify {
		t.Errorf("sources = %+v, want both sources in the order given", got.Sources)
	}
	if got.Extras.Source != "library" {
		t.Errorf("extras = %v, want the extras given", got.Extras)
	}
}
