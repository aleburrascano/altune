package artist_test

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"testing"
)

func TestOwnView_MarksTheSongsOfEachSectionTheListenerSaved(t *testing.T) {
	saved := find.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionPending}
	tide := find.Result{Kind: find.KindTrack, Title: "Tide Pool", Artists: []string{"Maple Sails"}}
	harbour := find.Result{Kind: find.KindTrack, Title: "Harbour Lights", Artists: []string{"Maple Sails"}}
	pier := find.Result{Kind: find.KindAlbum, Title: "Tide Pool", Artists: []string{"Maple Sails"}}
	view := artist.View{Sections: []artist.Section{
		{Kind: artist.SectionTopSongs, Results: []find.Result{tide, harbour}},
		{Kind: artist.SectionAlbums, Results: []find.Result{pier}},
	}}

	owned := artist.OwnView(view, map[string]find.Owned{music.TrackIdentityKey("Tide Pool", "Maple Sails"): saved})

	top := owned.Sections[0].Results
	if !top[0].Owns || top[0].Owned != saved {
		t.Errorf("Tide Pool = owns %v %+v, want the saved song", top[0].Owns, top[0].Owned)
	}
	if top[1].Owns {
		t.Errorf("Harbour Lights is marked owned, want only the saved song")
	}
	if owned.Sections[1].Results[0].Owns {
		t.Errorf("the album Tide Pool is marked owned, want only songs marked")
	}
	if view.Sections[0].Results[0].Owns {
		t.Errorf("OwnView changed the view it was given, want a marked copy")
	}
}
