package domain_test

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/librarytest"
	"strings"
	"testing"
	"time"
)

func TestNewTrackNumber(t *testing.T) {
	t.Parallel()
	tests := []struct {
		n       int
		invalid bool
	}{
		{n: 1}, {n: domain.MaxTrackNumber}, {n: 0, invalid: true}, {n: -1, invalid: true}, {n: domain.MaxTrackNumber + 1, invalid: true},
	}
	for _, tt := range tests {
		got, err := domain.NewTrackNumber(tt.n)
		if (err != nil) != tt.invalid {
			t.Errorf("NewTrackNumber(%d) refused = %v, want %v", tt.n, err != nil, tt.invalid)
		}
		if err == nil && got.Int() != tt.n {
			t.Errorf("NewTrackNumber(%d).Int() = %d", tt.n, got.Int())
		}
	}
}

func TestNewYear(t *testing.T) {
	t.Parallel()
	frozen := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		year    int
		invalid bool
	}{
		{year: 1860}, {year: 1984}, {year: 2027}, {year: 1859, invalid: true}, {year: 2028, invalid: true}, {year: -5, invalid: true},
	}
	for _, tt := range tests {
		got, err := domain.NewYear(tt.year, frozen)
		if (err != nil) != tt.invalid {
			t.Errorf("NewYear(%d) refused = %v, want %v", tt.year, err != nil, tt.invalid)
		}
		if err == nil && got.Int() != tt.year {
			t.Errorf("NewYear(%d).Int() = %d", tt.year, got.Int())
		}
	}
}

func TestTrack_FillTrackNumberOnlyFillsAnEmptyPosition(t *testing.T) {
	t.Parallel()
	track := librarytest.RestoreTrack(librarytest.TrackSnapshot{})
	first, _ := domain.NewTrackNumber(3)
	second, _ := domain.NewTrackNumber(9)

	if !track.FillTrackNumber(first) {
		t.Fatal("FillTrackNumber on an empty position = false, want true")
	}
	if track.FillTrackNumber(second) {
		t.Fatal("FillTrackNumber on a filled position = true, want false")
	}
	if got := track.TrackNumber(); got == nil || *got != 3 {
		t.Fatalf("TrackNumber = %v, want 3", got)
	}
}

func TestValidateIdempotencyKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		key     string
		invalid bool
	}{
		{name: "ordinary", key: "k-1"},
		{name: "at the limit", key: strings.Repeat("k", domain.MaxIdempotencyKeyLength)},
		{name: "empty", key: "", invalid: true},
		{name: "over the limit", key: strings.Repeat("k", domain.MaxIdempotencyKeyLength+1), invalid: true},
		{name: "NUL byte", key: "a\x00b", invalid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := domain.ValidateIdempotencyKey(tt.key) != nil; got != tt.invalid {
				t.Errorf("refused = %v, want %v", got, tt.invalid)
			}
		})
	}
}

func TestValidateFeaturedArtists_RefusesMoreThanTheMaximum(t *testing.T) {
	t.Parallel()
	feats := make([]domain.FeaturedArtist, domain.MaxFeaturedArtistsPerTrack+1)
	for i := range feats {
		feats[i] = domain.FeaturedArtist{Name: "Guest"}
	}

	if domain.ValidateFeaturedArtists(feats) == nil {
		t.Error("want a validation error over the maximum count")
	}
	if err := domain.ValidateFeaturedArtists(feats[:domain.MaxFeaturedArtistsPerTrack]); err != nil {
		t.Errorf("at the maximum: %v", err)
	}
}
