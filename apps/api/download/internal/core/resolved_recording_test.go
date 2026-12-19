package core_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"testing"
)

func TestResolvedRecording_SourceForFindsTheNamedProviderOrSaysItIsMissing(t *testing.T) {
	id := core.ResolvedRecording{Sources: []core.ProviderRef{
		{Provider: "deezer", ExternalID: "123"},
		{Provider: "youtube", ExternalID: "abc"},
	}}

	if got, ok := id.SourceFor("youtube"); !ok || got.ExternalID != "abc" {
		t.Errorf("SourceFor(youtube) = %+v %v", got, ok)
	}
	if _, ok := id.SourceFor("tidal"); ok {
		t.Error("SourceFor(tidal) should report missing")
	}
}

func TestResolvedRecording_OneKnownFactIsEnoughToBeAnIdentity(t *testing.T) {
	if !(core.ResolvedRecording{}).IsZero() {
		t.Error("a recording with no fact is an identity")
	}
	for name, known := range map[string]core.ResolvedRecording{
		"isrc":     {ISRC: "GBAYE0601498"},
		"mbid":     {MBID: "recording"},
		"duration": {Duration: music.KnownTrackLength(200)},
		"source":   {Sources: []core.ProviderRef{{Provider: "youtube", ExternalID: "abc"}}},
	} {
		if known.IsZero() {
			t.Errorf("a recording that knows its %s counts as none", name)
		}
	}
}
