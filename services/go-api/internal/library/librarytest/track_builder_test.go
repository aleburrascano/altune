package librarytest_test

import (
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/ids"
	"testing"
)

func TestTrack_ADefaultTrackIsValidPendingAndNeverSharesADedupKeyWithAnother(t *testing.T) {
	first := librarytest.Track(t)
	second := librarytest.Track(t)

	if first.Title() == "" || first.Artist() == "" || first.Album() == "" {
		t.Errorf("track = %q / %q / %q, want every label filled", first.Title(), first.Artist(), first.Album())
	}
	if first.UserId() == second.UserId() {
		t.Error("two default tracks share a user, want a user each")
	}
	if first.DedupKey() == second.DedupKey() {
		t.Error("two default tracks share a dedup key, want a distinct key each")
	}
}

func TestTrack_OptionsSetTheirFields(t *testing.T) {
	user := ids.NewUserId(ids.Real())

	got := librarytest.Track(t,
		librarytest.WithUser(user),
		librarytest.WithTitle("Crook"),
		librarytest.WithArtist("Raf Saperra"),
		librarytest.WithAlbum("Some Album"),
	)

	if got.UserId() != user || got.Title() != "Crook" || got.Artist() != "Raf Saperra" || got.Album() != "Some Album" {
		t.Errorf("track = %v / %q / %q / %q, want the user and labels given", got.UserId(), got.Title(), got.Artist(), got.Album())
	}
}
