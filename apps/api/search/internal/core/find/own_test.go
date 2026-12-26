package find_test

import (
	"altune/api/search/internal/core/find"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"testing"
)

func TestOwn_MarksEachFoundSongTheListenerSavedByItsTitleAndArtists(t *testing.T) {
	saved := find.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionReady}
	rhapsody := find.Result{Kind: find.KindTrack, Title: "Bohemian Rhapsody", Artists: []string{"Queen"}}
	cover := find.Result{Kind: find.KindTrack, Title: "Bohemian Rhapsody", Artists: []string{"Panic! At The Disco"}}
	opera := find.Result{Kind: find.KindAlbum, Title: "Bohemian Rhapsody", Artists: []string{"Queen"}}
	slate := find.Slate{Top: &rhapsody, Sections: []find.Section{
		{Kind: find.KindTrack, Results: []find.Result{cover}},
		{Kind: find.KindAlbum, Results: []find.Result{opera}},
	}}

	owned := find.Own(slate, map[string]find.Owned{music.TrackIdentityKey("Bohemian Rhapsody", "Queen"): saved})

	if !owned.Top.Owns || owned.Top.Owned != saved {
		t.Errorf("top = owns %v %+v, want the saved Queen song", owned.Top.Owns, owned.Top.Owned)
	}
	if owned.Sections[0].Results[0].Owns {
		t.Errorf("the Panic! At The Disco cover is marked owned, want only the Queen song the listener saved")
	}
	if owned.Sections[1].Results[0].Owns {
		t.Errorf("an album of the same title and artist is marked owned, want only songs marked")
	}
	if rhapsody.Owns {
		t.Errorf("Own changed the slate it was given, want a marked copy")
	}
}

func TestOwn_AListenerWhoSavedNothingHasNothingMarked(t *testing.T) {
	rhapsody := find.Result{Kind: find.KindTrack, Title: "Bohemian Rhapsody", Artists: []string{"Queen"}}

	owned := find.Own(find.Slate{Top: &rhapsody}, nil)

	if owned.Top.Owns {
		t.Errorf("top is marked owned with nothing saved")
	}
}
