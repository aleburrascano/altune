package core_test

import (
	"altune/api/download/internal/core"
	"testing"
)

func TestSourceFormat_TheMuxedFallbackOrAKnownBitrateUnderTheFloorIsLow(t *testing.T) {
	cases := []struct {
		name   string
		format core.SourceFormat
		floor  int
		want   bool
	}{
		{"the muxed fallback is low", core.SourceFormat{ID: "18", Kbps: 96}, 112, true},
		{"the muxed fallback is low whatever its reported bitrate", core.SourceFormat{ID: "18"}, 112, true},
		{"a bitrate under the floor is low", core.SourceFormat{ID: "139", Kbps: 96}, 112, true},
		{"a bitrate above the floor is not low", core.SourceFormat{ID: "140", Kbps: 130}, 112, false},
		{"a bitrate at the floor is not low", core.SourceFormat{ID: "140", Kbps: 112}, 112, false},
		{"an unknown bitrate on another format is not low", core.SourceFormat{ID: "140"}, 112, false},
		{"a zero floor never calls the muxed fallback low", core.SourceFormat{ID: "18", Kbps: 96}, 0, false},
		{"a zero floor never calls a low bitrate low", core.SourceFormat{ID: "139", Kbps: 48}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.format.IsLowBitrate(tc.floor); got != tc.want {
				t.Errorf("%+v.IsLowBitrate(%d) = %v, want %v", tc.format, tc.floor, got, tc.want)
			}
		})
	}
}

func TestSourceFormat_IsMuxedFallbackOnlyForTheMuxedFormat(t *testing.T) {
	formats := map[core.SourceFormatID]bool{core.MuxedFallbackFormatID: true, "251": false, "140": false, "": false}
	for id, want := range formats {
		if got := (core.SourceFormat{ID: id}).IsMuxedFallback(); got != want {
			t.Errorf("format %q IsMuxedFallback = %v, want %v", id, got, want)
		}
	}
}

func TestSourceKind_OnlyArtistAndLabelUploadsAreOfficial(t *testing.T) {
	cases := map[core.SourceKind]bool{
		core.OfficialAudio: true,
		core.OfficialVideo: true,
		core.LabelUpload:   true,
		core.FanUpload:     false,
		core.UserUpload:    false,
		"":                 false,
	}
	for kind, want := range cases {
		if got := kind.IsOfficial(); got != want {
			t.Errorf("%q.IsOfficial() = %v, want %v", kind, got, want)
		}
	}
}
