package store_test

import (
	"altune/api/search/internal/core/store"
	"testing"
)

func TestGeniusPage_IsOnePathSegmentWithNoSpace(t *testing.T) {
	for page, want := range map[store.GeniusPage]bool{
		"Drake":         true,
		"Lana-del-rey":  true,
		"":              false,
		"artists/Drake": false,
		"Lana del rey":  false,
	} {
		if got := page.Valid(); got != want {
			t.Errorf("GeniusPage(%q).Valid() = %v, want %v", page, got, want)
		}
	}
}

func TestWikidataID_IsQAndANumber(t *testing.T) {
	for id, want := range map[store.WikidataID]bool{
		"Q27671080": true,
		"Q1":        true,
		"":          false,
		"Q":         false,
		"Q012":      false,
		"P2373":     false,
		"q42":       false,
	} {
		if got := id.Valid(); got != want {
			t.Errorf("WikidataID(%q).Valid() = %v, want %v", id, got, want)
		}
	}
}
