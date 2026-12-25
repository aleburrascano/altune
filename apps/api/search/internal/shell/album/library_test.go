package album_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	albumcore "altune/api/search/internal/core/album"
	shellalbum "altune/api/search/internal/shell/album"
)

type shelfRows struct {
	tracks []ports.OwnedTrack
	err    error
}

func (s shelfRows) ListOwnedTracks(context.Context, ids.UserId) ([]ports.OwnedTrack, error) {
	return s.tracks, s.err
}

func libraryLoggingTo(t *testing.T, logs io.Writer, rows *shelfRows) *shellalbum.Library {
	t.Helper()
	library, err := shellalbum.NewLibrary(slog.New(slog.NewTextHandler(logs, nil)))
	if err != nil {
		t.Fatalf("NewLibrary: %v", err)
	}
	if rows == nil {
		return library
	}
	if err := library.Attach(shell.NewOwnershipReader(*rows)); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	return library
}

func ytLink(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id)}
}

func lowWaterKnown(t *testing.T) albumcore.Known {
	t.Helper()
	id, err := albumcore.NewID("MPREb_mapleLow001")
	if err != nil {
		t.Fatal(err)
	}
	return albumcore.Known{
		Listener: ids.NewUserId(ids.Real()),
		Page: albumcore.Page{ID: id, Header: albumcore.Header{Title: "Low Water", Artists: []string{"Maple Sails"}}, Tracks: []albumcore.Track{
			{Title: "Harbour Song 1", Artists: []string{"Maple Sails"}, Number: 1, Source: ytLink("mapleSong01")},
			{Title: "Tide Pool (feat. Guest Tide)", Artists: []string{"Maple Sails", "Guest Tide"}, Number: 2, Source: ytLink("mapleSong02")},
			{Title: "Low Water", Artists: []string{"Maple Sails"}, Number: 3, Source: ytLink("mapleSong03")},
		}},
	}
}

func TestNewLibrary_RefusesAMissingLoggerAndAttachAMissingReader(t *testing.T) {
	_, noLogger := shellalbum.NewLibrary(nil)
	library := libraryLoggingTo(t, io.Discard, nil)

	if !errors.Is(noLogger, shellalbum.ErrLoggerRequired) || !errors.Is(library.Attach(nil), shellalbum.ErrReaderRequired) {
		t.Errorf("errors = %v, %v; want a logger and a reader required", noLogger, library.Attach(nil))
	}
}

func TestLibrary_MarksEachTrackTheListenerSavedUnderItsTitleAndArtists(t *testing.T) {
	first, second := ids.NewTrackId(), ids.NewTrackId()
	rows := &shelfRows{tracks: []ports.OwnedTrack{
		{TrackID: first.String(), Title: "Harbour Song 1", Artist: "Maple Sails", AcquisitionStatus: "ready"},
		{TrackID: second.String(), Title: "Tide Pool (feat. Guest Tide)", Artist: "Maple Sails, Guest Tide", AcquisitionStatus: "pending"},
		{TrackID: ids.NewTrackId().String(), Title: "Low Water", Artist: "Dune Lanterns", AcquisitionStatus: "ready"},
	}}
	known := lowWaterKnown(t)

	got, err := libraryLoggingTo(t, io.Discard, rows).OwnAlbum(t.Context(), known)
	if err != nil {
		t.Fatalf("OwnAlbum: %v", err)
	}
	tracks := known.Page.Tracks
	if o := got.Owned[albumcore.OwnershipKey(tracks[0])]; o != (albumcore.Owned{Track: first, Status: music.AcquisitionReady}) {
		t.Errorf("first = %+v, want %s ready", o, first)
	}
	if o := got.Owned[albumcore.OwnershipKey(tracks[1])]; o != (albumcore.Owned{Track: second, Status: music.AcquisitionPending}) {
		t.Errorf("second = %+v, want %s pending", o, second)
	}
	if _, ok := got.Owned[albumcore.OwnershipKey(tracks[2])]; ok || len(got.Owned) != 2 {
		t.Errorf("owned = %+v, want two tracks: Low Water by another artist is not this one", got.Owned)
	}
}

func TestLibrary_AFailingReadLeavesEveryTrackUnownedAndSaysSoInTheLog(t *testing.T) {
	var logs bytes.Buffer
	rows := &shelfRows{err: errors.New("connection refused")}

	got, err := libraryLoggingTo(t, &logs, rows).OwnAlbum(t.Context(), lowWaterKnown(t))

	if err != nil || len(got.Owned) != 0 || len(got.Page.Tracks) != 3 {
		t.Errorf("OwnAlbum = %+v, %v; want the tracks with none owned and no error", got.Owned, err)
	}
	if !strings.Contains(logs.String(), "msg=search.album.ownership_failed") || !strings.Contains(logs.String(), "connection refused") {
		t.Errorf("logs = %q, want the failed read with its cause", logs.String())
	}
}

func TestLibrary_BeforeAReaderIsAttachedNoTrackIsOwnedAndTheLogSaysWhy(t *testing.T) {
	var logs bytes.Buffer

	got, err := libraryLoggingTo(t, &logs, nil).OwnAlbum(t.Context(), lowWaterKnown(t))

	if err != nil || len(got.Owned) != 0 {
		t.Errorf("OwnAlbum = %+v, %v; want none owned and no error", got.Owned, err)
	}
	if !strings.Contains(logs.String(), "msg=search.album.ownership_failed") || !strings.Contains(logs.String(), "attached") {
		t.Errorf("logs = %q, want the failure to say no reader is attached", logs.String())
	}
}

func TestLibrary_ARowWithAStatusOrIDItCannotReadIsLeftUnownedAndLogged(t *testing.T) {
	var logs bytes.Buffer
	rows := &shelfRows{tracks: []ports.OwnedTrack{
		{TrackID: ids.NewTrackId().String(), Title: "Harbour Song 1", Artist: "Maple Sails", AcquisitionStatus: "archived"},
		{TrackID: "not-a-track", Title: "Low Water", Artist: "Maple Sails", AcquisitionStatus: "ready"},
	}}

	got, err := libraryLoggingTo(t, &logs, rows).OwnAlbum(t.Context(), lowWaterKnown(t))

	if err != nil || len(got.Owned) != 0 {
		t.Errorf("OwnAlbum = %+v, %v; want none owned and no error", got.Owned, err)
	}
	if strings.Count(logs.String(), "msg=search.album.owned_track_unread") != 2 {
		t.Errorf("logs = %q, want each unread row logged once", logs.String())
	}
}

func TestLibrary_OwnedGivesEachSavedTrackUnderItsTitleAndArtistKey(t *testing.T) {
	var logs bytes.Buffer
	saved := ids.NewTrackId()
	rows := &shelfRows{tracks: []ports.OwnedTrack{
		{TrackID: saved.String(), Title: "Harbour Song 1", Artist: "Maple Sails", AcquisitionStatus: "pending"},
		{TrackID: "not-a-track", Title: "Low Water", Artist: "Maple Sails", AcquisitionStatus: "ready"},
	}}

	owned, ok := libraryLoggingTo(t, &logs, rows).Owned(t.Context(), ids.NewUserId(ids.Real()))

	want := albumcore.Owned{Track: saved, Status: music.AcquisitionPending}
	if !ok || len(owned) != 1 || owned[music.TrackIdentityKey("Harbour Song 1", "Maple Sails")] != want {
		t.Errorf("Owned = %+v, %v; want only Harbour Song 1, pending", owned, ok)
	}
	if strings.Count(logs.String(), "msg=search.album.owned_track_unread") != 1 {
		t.Errorf("logs = %q, want the unread row logged once", logs.String())
	}
}

func TestLibrary_OwnedOfAFailingReadOrNoReaderIsUnknownAndLogged(t *testing.T) {
	for name, rows := range map[string]*shelfRows{"failing read": {err: errors.New("connection refused")}, "no reader": nil} {
		var logs bytes.Buffer

		owned, ok := libraryLoggingTo(t, &logs, rows).Owned(t.Context(), ids.NewUserId(ids.Real()))

		if ok || len(owned) != 0 || !strings.Contains(logs.String(), "msg=search.album.ownership_failed") {
			t.Errorf("%s: Owned = %+v, %v, logs %q; want unknown and the failure logged", name, owned, ok, logs.String())
		}
	}
}
