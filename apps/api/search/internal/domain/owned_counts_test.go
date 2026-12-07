package domain_test

import (
	"altune/api/search/internal/domain"
	"testing"
)

func TestOwnedCounts_FoldsSpellingsToOneKey(t *testing.T) {
	counts := domain.NewOwnedCounts([]domain.OwnedEntry{
		{Album: "Rumours", AlbumArtist: "Fleetwood Mac", Artist: "Fleetwood Mac"},
		{Album: "RUMOURS", AlbumArtist: "fleetwood mac", Artist: "Fleetwood Mac"},
	})

	if got := counts.ForArtist("Fleetwood  Mac"); got != 2 {
		t.Errorf("ForArtist = %d, want 2", got)
	}
	if got := counts.ForAlbum("Rumours", "Fleetwood Mac"); got != 2 {
		t.Errorf("ForAlbum = %d, want 2", got)
	}
}

func TestOwnedCounts_CountsArtistAndAlbumNamedOnlyWithSymbols(t *testing.T) {
	counts := domain.NewOwnedCounts([]domain.OwnedEntry{
		{Album: "!!!", AlbumArtist: "!!!", Artist: "!!!"},
		{Album: "???", AlbumArtist: "???", Artist: "???"},
	})

	if got := counts.ForArtist("!!!"); got != 1 {
		t.Errorf("ForArtist(!!!) = %d, want 1", got)
	}
	if got := counts.ForAlbum("!!!", "!!!"); got != 1 {
		t.Errorf("ForAlbum(!!!, !!!) = %d, want 1", got)
	}
	if got := counts.ForAlbum("!!!", ""); got != 1 {
		t.Errorf("ForAlbum(!!!, no artist) = %d, want 1", got)
	}
	if got := counts.ForAlbum("!!!", "???"); got != 0 {
		t.Errorf("ForAlbum(!!!, ???) = %d, want 0: different symbol names must not share a key", got)
	}
}

func TestOwnedCounts_AlbumOwnerFallsBackToTheTrackArtist(t *testing.T) {
	counts := domain.NewOwnedCounts([]domain.OwnedEntry{
		{Album: "÷", Artist: "Ed Sheeran"},
		{Album: "÷", AlbumArtist: "+", Artist: "Someone Else"},
	})

	if got := counts.ForAlbum("÷", "Ed Sheeran"); got != 1 {
		t.Errorf("ForAlbum(÷, Ed Sheeran) = %d, want 1", got)
	}
	if got := counts.ForAlbum("÷", "+"); got != 1 {
		t.Errorf("ForAlbum(÷, +) = %d, want 1", got)
	}
}

func TestOwnedCounts_IgnoresBlankNames(t *testing.T) {
	counts := domain.NewOwnedCounts([]domain.OwnedEntry{{Album: "  ", Artist: ""}})

	if got := counts.ForArtist(""); got != 0 {
		t.Errorf("ForArtist(blank) = %d, want 0", got)
	}
	if got := counts.ForAlbum("", "x"); got != 0 {
		t.Errorf("ForAlbum(blank) = %d, want 0", got)
	}
}
