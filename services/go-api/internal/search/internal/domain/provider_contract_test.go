package domain_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/music"
	"reflect"
	"testing"
)

func TestRecordTypeVocabulary_ParseFoldsCaseAndPaddingAndMapsOnlyItsOwnWords(t *testing.T) {
	vocabulary := domain.RecordTypeVocabulary{
		"album":  domain.RecordTypeAlbum,
		"single": domain.RecordTypeSingle,
		"ep":     domain.RecordTypeEP,
	}
	tests := []struct {
		name string
		raw  string
		want domain.RecordType
	}{
		{"exact", "album", domain.RecordTypeAlbum},
		{"upper", "SINGLE", domain.RecordTypeSingle},
		{"mixed case", "Ep", domain.RecordTypeEP},
		{"padded", "  album ", domain.RecordTypeAlbum},
		{"word outside this provider's vocabulary", "compilation", domain.RecordTypeUnknown},
		{"empty", "", domain.RecordTypeUnknown},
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
			if got := domain.ValidISRC(tt.raw); got != tt.want {
				t.Errorf("ValidISRC(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestPutTypedExtras_ProjectsTheTypedFieldsOntoTheirWireKeys(t *testing.T) {
	r := memory.NewResult(
		0,
		"",
		memory.WithRecordType(domain.RecordTypeEP),
		memory.WithISRCCode("GBARL1600460"),
		memory.WithUPC("724384960650"),
		memory.WithDuration(222),
		memory.WithTrackPosition(domain.TrackPosition{Disc: 2, Track: 4}),
		memory.WithExplicit(domain.BoolPtr(true)),
		memory.WithArtworkPath(domain.ArtworkPathIdentity),
	)

	want := domain.Extras{
		ArtworkPath: domain.ArtworkPathIdentity,
		DiscNumber:  2,
		Duration:    music.KnownTrackLength(222),
		Explicit:    domain.BoolPtr(true),
		ISRC:        "GBARL1600460",
		RecordType:  domain.RecordTypeEP,
		TrackNumber: 4,
		UPC:         "724384960650",
	}
	if got := (domain.Extras{}).WithResult(r); !reflect.DeepEqual(got, want) {
		t.Errorf("extras = %+v, want exactly %+v", got, want)
	}
}

func TestArtworkConfidenceRank_ReadsTheTypedPath(t *testing.T) {
	tests := []struct {
		name string
		path domain.ArtworkPath
		want int
	}{
		{"durable identity", domain.ArtworkPathDurableIdentity, domain.ArtworkRankIdentity},
		{"identity", domain.ArtworkPathIdentity, domain.ArtworkRankIdentity},
		{"name search", domain.ArtworkPathName, domain.ArtworkRankProvider},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := memory.NewResult(0, "", memory.WithImageURL("https://img/x.jpg"), memory.WithArtworkPath(tt.path))
			if tt.path == domain.ArtworkPathName {
				r.ISRC = "GBARL1600460"
			}
			if got := r.ArtworkConfidenceRank(); got != tt.want {
				t.Errorf("rank = %d, want %d", got, tt.want)
			}
		})
	}
}
