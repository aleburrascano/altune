package core_test

import (
	"altune/api/download/internal/core"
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
