package core_test

import (
	"altune/api/search/internal/core"
	"testing"
)

func TestParseRecordType_keepsOnlyTheKnownTypesAndIsCaseSensitive(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want core.RecordType
	}{
		{"album", "album", core.RecordTypeAlbum},
		{"single", "single", core.RecordTypeSingle},
		{"ep", "ep", core.RecordTypeEP},
		{"compilation", "compilation", core.RecordTypeCompilation},
		{"empty", "", core.RecordTypeUnknown},
		{"unknown type", "compile", core.RecordTypeUnknown},
		{"capitalised is not folded", "Album", core.RecordTypeUnknown},
		{"padded is not trimmed", " ep", core.RecordTypeUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := core.ParseRecordType(tt.raw); got != tt.want {
				t.Errorf("ParseRecordType(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestRecordType_RankPutsSpecificTypesAboveAlbumAndUnknownLast(t *testing.T) {
	tests := []struct {
		name string
		rt   core.RecordType
		want int
	}{
		{"single", core.RecordTypeSingle, 2},
		{"ep", core.RecordTypeEP, 2},
		{"compilation", core.RecordTypeCompilation, 2},
		{"album", core.RecordTypeAlbum, 1},
		{"unknown", core.RecordTypeUnknown, 0},
		{"unrecognised provider type", core.RecordType("compile"), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rt.Rank(); got != tt.want {
				t.Errorf("RecordType(%q).Rank() = %d, want %d", tt.rt, got, tt.want)
			}
		})
	}
}
