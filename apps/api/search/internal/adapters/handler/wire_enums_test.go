package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/core"
	"slices"
	"testing"
)

func TestWireEnums_EveryResultKindHasAWireName(t *testing.T) {
	kinds := []string{
		string(handler.ResultKindNameUnknown), string(handler.ResultKindNameArtist), string(handler.ResultKindNameAlbum),
		string(handler.ResultKindNameTrack), string(handler.ResultKindNamePlaylist),
	}
	for kind := core.ResultKindUnknown; kind <= core.ResultKindPlaylist; kind++ {
		if !slices.Contains(kinds, kind.String()) {
			t.Errorf("result kind %d writes %q, which no ResultKindName holds", kind, kind.String())
		}
	}
}
