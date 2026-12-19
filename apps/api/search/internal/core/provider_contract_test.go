package core_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"reflect"
	"testing"
)

func TestRecordTypeVocabulary_ParseFoldsCaseAndPaddingAndMapsOnlyItsOwnWords(t *testing.T) {
	vocabulary := core.RecordTypeVocabulary{
		"album":  core.RecordTypeAlbum,
		"single": core.RecordTypeSingle,
		"ep":     core.RecordTypeEP,
	}
	tests := []struct {
		name string
		raw  string
		want core.RecordType
	}{
		{"exact", "album", core.RecordTypeAlbum},
		{"upper", "SINGLE", core.RecordTypeSingle},
		{"mixed case", "Ep", core.RecordTypeEP},
		{"padded", "  album ", core.RecordTypeAlbum},
		{"word outside this provider's vocabulary", "compilation", core.RecordTypeUnknown},
		{"empty", "", core.RecordTypeUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vocabulary.Parse(tt.raw); got != tt.want {
				t.Errorf("Parse(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestValidISRC_ReturnsTheCanonicalFormOrEmpty(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"already canonical", "GBARL1600460", "GBARL1600460"},
		{"dashed lower case", "gb-arl-16-00460", "GBARL1600460"},
		{"padded", " GBARL1600460 ", "GBARL1600460"},
		{"too short", "GBARL16004", ""},
		{"not alphanumeric", "GBARL16004!0", ""},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := core.ValidISRC(tt.raw); got != tt.want {
				t.Errorf("ValidISRC(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestPutTypedExtras_ProjectsTheTypedFieldsOntoTheirWireKeys(t *testing.T) {
	r := memory.NewResult(
		0,
		"",
		memory.WithRecordType(core.RecordTypeEP),
		memory.WithISRCCode("GBARL1600460"),
		memory.WithUPC("724384960650"),
		memory.WithDuration(222),
		memory.WithTrackPosition(core.TrackPosition{Disc: 2, Track: 4}),
		memory.WithExplicit(core.BoolPtr(true)),
		memory.WithArtworkPath(core.ArtworkPathIdentity),
	)

	want := core.Extras{
		ArtworkPath: core.ArtworkPathIdentity,
		DiscNumber:  2,
		Duration:    music.KnownTrackLength(222),
		Explicit:    core.BoolPtr(true),
		ISRC:        "GBARL1600460",
		RecordType:  core.RecordTypeEP,
		TrackNumber: 4,
		UPC:         "724384960650",
	}
	if got := (core.Extras{}).WithResult(r); !reflect.DeepEqual(got, want) {
		t.Errorf("extras = %+v, want exactly %+v", got, want)
	}
}

func TestArtworkConfidenceRank_ReadsTheTypedPath(t *testing.T) {
	tests := []struct {
		name string
		path core.ArtworkPath
		want int
	}{
		{"durable identity", core.ArtworkPathDurableIdentity, core.ArtworkRankIdentity},
		{"identity", core.ArtworkPathIdentity, core.ArtworkRankIdentity},
		{"name search", core.ArtworkPathName, core.ArtworkRankProvider},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := memory.NewResult(0, "", memory.WithImageURL("https://img/x.jpg"), memory.WithArtworkPath(tt.path))
			if tt.path == core.ArtworkPathName {
				r.ISRC = "GBARL1600460"
			}
			if got := r.ArtworkConfidenceRank(); got != tt.want {
				t.Errorf("rank = %d, want %d", got, tt.want)
			}
		})
	}
}
