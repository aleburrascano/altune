package album_test

import (
	"altune/api/search/internal/core/album"
	"altune/api/shared/music"
	"testing"
)

func TestOwnershipKey_IsTheKeyTheLibraryGivesTheSongTheWebSavesFromThePage(t *testing.T) {
	track := album.Track{Title: "Tide Pool (feat. Guest Tide)", Artists: []string{"Maple Sails", "Guest Tide"}}

	saved := music.TrackIdentityKey("Tide Pool (feat. Guest Tide)", "Maple Sails, Guest Tide")
	if got := album.OwnershipKey(track); got != saved {
		t.Errorf("OwnershipKey = %q, want %q: the title and the artists joined by \", \", as the web saves them", got, saved)
	}
}

func TestOwnershipKey_TheSameTitleByOtherArtistsIsAnotherSong(t *testing.T) {
	ours := album.OwnershipKey(album.Track{Title: "Shore", Artists: []string{"Quiet Ferry"}})
	theirs := album.OwnershipKey(album.Track{Title: "Shore", Artists: []string{"Dune Lanterns"}})

	if ours == "" || ours == theirs {
		t.Errorf("keys = %q and %q, want two different keys", ours, theirs)
	}
}
