package searchfromlibrary_test

import (
	"altune/api/app/internal/adapters/searchfromlibrary"
	"altune/api/library"
	"altune/api/search"
	"altune/api/shared/ids"
	"context"
	"errors"
	"reflect"
	"testing"
)

type fakeRefs struct {
	refs []library.OwnedTrackRef
	err  error
}

func (f fakeRefs) ListOwnedTrackRefs(context.Context, ids.UserId) ([]library.OwnedTrackRef, error) {
	return f.refs, f.err
}

func testUser() ids.UserId {
	return ids.NewUserId(ids.Real())
}

func TestListOwnedTracks_CarriesEveryFieldOfEachRefInOrder(t *testing.T) {
	num := 4
	first, second := ids.NewTrackId(), ids.NewTrackId()
	tracks, err := searchfromlibrary.NewOwnedTracks(fakeRefs{refs: []library.OwnedTrackRef{
		{ID: first, Title: "Black", Artist: "Pearl Jam", DownloadStatus: "ready", TrackNumber: &num, ISRC: "us-sm1-91-00002", Album: "Ten"},
		{ID: second, Title: "Alive", Artist: "Pearl Jam"},
	}}).ListOwnedTracks(t.Context(), testUser())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []search.OwnedTrack{
		{TrackID: first.String(), Title: "Black", Artist: "Pearl Jam", AcquisitionStatus: "ready", TrackNumber: &num, ISRC: "us-sm1-91-00002", Album: "Ten"},
		{TrackID: second.String(), Title: "Alive", Artist: "Pearl Jam"},
	}
	if !reflect.DeepEqual(tracks, want) || tracks[0].TrackNumber != &num {
		t.Errorf("tracks = %+v, want %+v", tracks, want)
	}
}

func TestListOwnedTracks_NoRefsIsNoTracks(t *testing.T) {
	tracks, err := searchfromlibrary.NewOwnedTracks(fakeRefs{}).ListOwnedTracks(t.Context(), testUser())

	if err != nil || len(tracks) != 0 {
		t.Errorf("tracks = %v, err = %v; want none and no error", tracks, err)
	}
}

func TestListOwnedTracks_ReturnsTheCatalogError(t *testing.T) {
	cause := errors.New("db down")

	tracks, err := searchfromlibrary.NewOwnedTracks(fakeRefs{err: cause}).ListOwnedTracks(t.Context(), testUser())

	if !errors.Is(err, cause) || tracks != nil {
		t.Errorf("tracks = %v, err = %v; want none and %v", tracks, err, cause)
	}
}
