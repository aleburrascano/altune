package searchfromlibrary_test

import (
	"altune/go-api/internal/app/bridges/searchfromlibrary"
	"altune/go-api/internal/library"
	"altune/go-api/internal/search"
	"altune/go-api/internal/shared/ids"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fakeRefs struct {
	refs []library.OwnedTrackRef
	err  error
}

func (f fakeRefs) ListOwnedTrackRefs(context.Context, ids.UserId) ([]library.OwnedTrackRef, error) {
	return f.refs, f.err
}

func testUser() ids.UserId {
	return ids.NewUserId(uuid.New())
}

func TestListOwnedTracks_CarriesEveryFieldOfEachRefInOrder(t *testing.T) {
	num := 4
	first, second := ids.NewTrackId(), ids.NewTrackId()
	tracks, err := searchfromlibrary.NewOwnedTracks(fakeRefs{refs: []library.OwnedTrackRef{
		{ID: first, Title: "Black", Artist: "Pearl Jam", DownloadStatus: "ready", TrackNumber: &num, ISRC: "us-sm1-91-00002", Album: "Ten"},
		{ID: second, Title: "Alive", Artist: "Pearl Jam"},
	}}).ListOwnedTracks(context.Background(), testUser())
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
	tracks, err := searchfromlibrary.NewOwnedTracks(fakeRefs{}).ListOwnedTracks(context.Background(), testUser())

	if err != nil || len(tracks) != 0 {
		t.Errorf("tracks = %v, err = %v; want none and no error", tracks, err)
	}
}

func TestListOwnedTracks_ReturnsTheCatalogError(t *testing.T) {
	cause := errors.New("db down")

	tracks, err := searchfromlibrary.NewOwnedTracks(fakeRefs{err: cause}).ListOwnedTracks(context.Background(), testUser())

	if !errors.Is(err, cause) || tracks != nil {
		t.Errorf("tracks = %v, err = %v; want none and %v", tracks, err, cause)
	}
}

type recordingSetter struct {
	calls   int
	lastNum int
	lastId  string
	err     error
}

func (r *recordingSetter) Execute(_ context.Context, _ ids.UserId, trackId library.TrackId, n int) (bool, error) {
	r.calls++
	r.lastNum = n
	r.lastId = trackId.String()
	return r.err == nil, r.err
}

func TestFillTrackNumber_PassesIdAndPositionThrough(t *testing.T) {
	setter := &recordingSetter{}
	filler := searchfromlibrary.NewTrackNumberFiller(setter)

	id := ids.TrackIdFromUUID(uuid.New())
	if err := filler.FillTrackNumber(context.Background(), testUser(), id, 7); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if setter.calls != 1 || setter.lastNum != 7 || setter.lastId != id.String() {
		t.Errorf("setter calls=%d lastNum=%d lastId=%q, want 1/7/%q", setter.calls, setter.lastNum, setter.lastId, id)
	}
}

func TestFillTrackNumber_WrapsTheSettersError(t *testing.T) {
	cause := errors.New("db down")
	filler := searchfromlibrary.NewTrackNumberFiller(&recordingSetter{err: cause})

	err := filler.FillTrackNumber(context.Background(), testUser(), ids.TrackIdFromUUID(uuid.New()), 3)

	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "fill track number") {
		t.Fatalf("err = %v, want it to wrap %v under %q", err, cause, "fill track number")
	}
}
