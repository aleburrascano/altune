package core_test

import (
	"altune/api/search/internal/core"
	"testing"
)

func TestParseResultKind(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    core.ResultKind
		wantErr bool
	}{
		{name: "artist", input: "artist", want: core.ResultKindArtist},
		{name: "album", input: "album", want: core.ResultKindAlbum},
		{name: "track", input: "track", want: core.ResultKindTrack},
		{name: "playlist", input: "playlist", want: core.ResultKindPlaylist},
		{name: "invalid", input: "podcast", wantErr: true},
		{name: "empty", input: "", wantErr: true},
		{name: "uppercase rejected", input: "Artist", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := core.ParseResultKind(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("ParseResultKind(%q) expected error, got %v", tt.input, got)
			}
			if tt.wantErr {
				return
			}
			if err != nil {
				t.Fatalf("ParseResultKind(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseResultKind(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestResultKind_String(t *testing.T) {
	tests := []struct {
		kind core.ResultKind
		want string
	}{
		{core.ResultKindUnknown, "unknown"},
		{core.ResultKindArtist, "artist"},
		{core.ResultKindAlbum, "album"},
		{core.ResultKindTrack, "track"},
		{core.ResultKindPlaylist, "playlist"},
		{core.ResultKind(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.kind.String()
			if got != tt.want {
				t.Errorf("ResultKind(%d).String() = %q, want %q", tt.kind, got, tt.want)
			}
		})
	}
}

func TestParseResultKind_RoundTrip(t *testing.T) {
	kinds := []core.ResultKind{core.ResultKindArtist, core.ResultKindAlbum, core.ResultKindTrack, core.ResultKindPlaylist}
	for _, k := range kinds {
		t.Run(k.String(), func(t *testing.T) {
			parsed, err := core.ParseResultKind(k.String())
			if err != nil {
				t.Fatalf("round-trip failed for %v: %v", k, err)
			}
			if parsed != k {
				t.Errorf("round-trip: got %v, want %v", parsed, k)
			}
		})
	}
}
