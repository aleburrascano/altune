package store_test

import (
	"altune/api/search/internal/core/store"
	"testing"
)

func TestReleasesOf_TheLabelAndBarcodeComeFromTheEarliestReleaseThatHasEach(t *testing.T) {
	got := store.ReleasesOf([]store.Release{
		{Year: 2026, Barcode: "602475470029", Label: "Warner"},
		{Year: 2025, Label: "SMB Music"},
		{Year: 2025, Barcode: "602475470012"},
		{Barcode: "000000000000", Label: "Unknown year"},
	})

	if got.Label != "SMB Music" || got.Barcode != "602475470012" {
		t.Errorf("ReleasesOf = %+v, want label SMB Music and barcode 602475470012", got)
	}
}
