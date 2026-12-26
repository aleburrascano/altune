package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/shell"
	"slices"
	"testing"
	"time"
)

var testNow = time.Date(2026, 11, 25, 10, 30, 0, 0, time.FixedZone("UTC+2", 2*3600))

func atTestNow() time.Time { return testNow }

func TestRefreshDueUnreleased_AsksForWhatIsDueAtTheClocksInstantInUTC(t *testing.T) {
	store := &dueStore{}
	svc := refreshService(t, &memory.GeniusSongCatalog{}, store)

	if err := shell.RefreshDueUnreleased(svc, atTestNow)(t.Context()); err != nil {
		t.Fatalf("run: %v", err)
	}

	if !store.gotNow.Equal(testNow) || store.gotNow.Location() != time.UTC {
		t.Errorf("Due was asked as of %v, want %v in UTC", store.gotNow, testNow.UTC())
	}
}

func TestRefreshDueUnreleased_EachRunAsksTheStoreForAtMostTwoArtists(t *testing.T) {
	store := &dueStore{}
	svc := refreshService(t, &memory.GeniusSongCatalog{}, store)

	if err := shell.RefreshDueUnreleased(svc, atTestNow)(t.Context()); err != nil {
		t.Fatalf("run: %v", err)
	}

	if !slices.Equal([]int{store.gotLimit}, []int{2}) {
		t.Errorf("Due limit = %d, want 2", store.gotLimit)
	}
}
