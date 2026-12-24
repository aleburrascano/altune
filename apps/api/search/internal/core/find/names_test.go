package find_test

import (
	"altune/api/search/internal/core/find"
	"testing"
)

func TestSameTitle_TheDeluxeEditionWordingIsOneEdition(t *testing.T) {
	for _, wording := range []string{"DAMN. (Deluxe Edition)", "DAMN. (Deluxe Version)", "DAMN. - Deluxe Edition"} {
		if !find.SameTitle(wording, "DAMN. (Deluxe)") {
			t.Fatalf("SameTitle(%q, %q) = false, want true", wording, "DAMN. (Deluxe)")
		}
	}
}

func TestSameTitle_TheDeluxeEditionStaysApartFromTheStandardOne(t *testing.T) {
	if find.SameTitle("DAMN.", "DAMN. (Deluxe Edition)") {
		t.Fatalf("SameTitle(%q, %q) = true, want false", "DAMN.", "DAMN. (Deluxe Edition)")
	}
}
