package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"errors"
	"testing"
)

func TestDeezerEnricher_ResolveRecordsArgumentsAndReturnsResolvedID(t *testing.T) {
	f := &memory.DeezerEnricher{ResolvedID: "42"}

	id, err := f.ResolveID(t.Context(), core.ResultKindTrack, "a", "t")

	if err != nil || id != "42" || f.Resolves != 1 || f.LastArtist != "a" || f.LastTitle != "t" {
		t.Fatalf("got (%q, %v), resolves=%d last=(%q,%q)", id, err, f.Resolves, f.LastArtist, f.LastTitle)
	}
}

func TestDeezerEnricher_ResolveErrorReturnsEmptyID(t *testing.T) {
	boom := errors.New("boom")
	f := &memory.DeezerEnricher{ResolvedID: "42", ResolveErr: boom}

	id, err := f.ResolveID(t.Context(), core.ResultKindTrack, "a", "t")

	if id != "" || !errors.Is(err, boom) {
		t.Fatalf("got (%q, %v), want (\"\", boom)", id, err)
	}
}
