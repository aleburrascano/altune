package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

type stubOwnershipReader struct {
	owned     map[string]ports.OwnedTrack
	err       error
	counts    domain.OwnedCounts
	countsErr error
}

func (r stubOwnershipReader) OwnedByTitleArtist(context.Context, ids.UserId) (map[string]ports.OwnedTrack, error) {
	return r.owned, r.err
}

func (r stubOwnershipReader) OwnedCounts(context.Context, ids.UserId) (domain.OwnedCounts, error) {
	return r.counts, r.countsErr
}

func ownedCountsOf(entries ...domain.OwnedEntry) domain.OwnedCounts {
	return domain.NewOwnedCounts(entries)
}

func TestStampOwnership_AlbumAndArtistCarryTheCountOfMatchingLibraryTracks(t *testing.T) {
	bg := memory.NewTracker(t)
	reader := stubOwnershipReader{counts: ownedCountsOf(
		domain.OwnedEntry{Album: "Currents", Artist: "Tame Impala"},
		domain.OwnedEntry{Album: "currents ", AlbumArtist: "TAME IMPALA", Artist: "Tame Impala feat. X"},
		domain.OwnedEntry{Album: "Currents", Artist: "Someone Else"},
		domain.OwnedEntry{Album: "Lonerism", Artist: "Tame Impala"},
		domain.OwnedEntry{Artist: "Tame Impala"},
	)}
	svc := memory.NewOwnership(t, bg, reader, service.AbsentTrackNumberFiller{})
	album := &domain.Extras{}
	albumNoArtist := &domain.Extras{}
	artist := &domain.Extras{}
	absentAlbum := &domain.Extras{}
	absentArtist := &domain.Extras{}
	track := &domain.Extras{}

	svc.StampOwnership(t.Context(), testUser(), []service.OwnableItem{
		{Kind: "album", Title: "Currents", Artist: "tame impala", Extras: album},
		{Kind: "album", Title: "Currents", Extras: albumNoArtist},
		{Kind: "artist", Title: " Tame Impala", Extras: artist},
		{Kind: "album", Title: "Currents", Artist: "Nobody", Extras: absentAlbum},
		{Kind: "artist", Title: "Nobody", Extras: absentArtist},
		{Kind: "track", Title: "Currents", Artist: "Tame Impala", Extras: track},
	})

	got := []int{album.OwnedCount, albumNoArtist.OwnedCount, artist.OwnedCount, absentAlbum.OwnedCount, absentArtist.OwnedCount, track.OwnedCount}
	want := []int{2, 3, 3, 0, 0, 0}
	if !slices.Equal(got, want) {
		t.Errorf("owned counts = %v, want %v", got, want)
	}
}

func TestStampOwnership_AnAlbumWithNoTitleOwnsNothing(t *testing.T) {
	bg := memory.NewTracker(t)
	svc := memory.NewOwnership(t, bg, stubOwnershipReader{counts: ownedCountsOf(domain.OwnedEntry{Artist: "A"})}, service.AbsentTrackNumberFiller{})
	album := &domain.Extras{}

	svc.StampOwnership(t.Context(), testUser(), []service.OwnableItem{{Kind: "album", Title: "", Artist: "A", Extras: album}})

	if album.OwnedCount != 0 {
		t.Errorf("OwnedCount = %d, want 0", album.OwnedCount)
	}
}

func TestStampOwnership_ACountsFailureLeavesTheCountUnsetAndStillStampsTracks(t *testing.T) {
	bg := memory.NewTracker(t)
	reader := stubOwnershipReader{
		owned:     map[string]ports.OwnedTrack{music.TrackIdentityKey("Song", "Artist"): {TrackID: "t1", AcquisitionStatus: "ready"}},
		countsErr: errors.New("db down"),
	}
	svc := memory.NewOwnership(t, bg, reader, service.AbsentTrackNumberFiller{})
	album := &domain.Extras{}
	track := &domain.Extras{}

	svc.StampOwnership(t.Context(), testUser(), []service.OwnableItem{
		{Kind: "album", Title: "A", Artist: "B", Extras: album},
		{Kind: "track", Title: "Song", Artist: "Artist", Extras: track},
	})

	if album.OwnedCount != 0 || track.OwnedTrackID != "t1" {
		t.Errorf("album count = %d, track id = %q, want 0 and t1", album.OwnedCount, track.OwnedTrackID)
	}
}

type panickingTrackNumberFiller struct{ called chan struct{} }

func (f panickingTrackNumberFiller) FillTrackNumber(context.Context, ids.UserId, ids.TrackId, int) error {
	defer close(f.called)
	panic("track number fill exploded")
}

type stallingTrackNumberFiller struct {
	entered chan struct{}
	release chan struct{}
}

func (f stallingTrackNumberFiller) FillTrackNumber(ctx context.Context, _ ids.UserId, _ ids.TrackId, _ int) error {
	close(f.entered)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-f.release:
		return nil
	}
}

func stallingFiller() stallingTrackNumberFiller {
	return stallingTrackNumberFiller{entered: make(chan struct{}), release: make(chan struct{})}
}

func fillableItem() service.OwnableItem {
	item, _ := ownable("track", "Song", "Artist", domain.Extras{OwnedTrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"})
	item.Album, item.ISRC, item.TrackPosition = "Album", "USRC17607839", domain.TrackPosition{Disc: 1, Track: 3}
	return item
}

func fillableReader() stubOwnershipReader {
	return stubOwnershipReader{owned: map[string]ports.OwnedTrack{
		music.TrackIdentityKey("Song", "Artist"): {TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001", Title: "Song", Artist: "Artist", ISRC: "USRC17607839", Album: "Album"},
	}}
}

func ownable(kind, title, artist string, extras domain.Extras) (service.OwnableItem, *domain.Extras) {
	holder := &extras
	return service.OwnableItem{Kind: kind, Title: title, Artist: artist, Extras: holder}, holder
}

func TestStampOwnership_StampsOwnedTracksOnly(t *testing.T) {
	bg := memory.NewTracker(t)
	svc := memory.NewOwnership(t, bg, stubOwnershipReader{owned: map[string]ports.OwnedTrack{
		music.TrackIdentityKey("Song", "Artist"): {TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0002", AcquisitionStatus: "ready"},
	}}, service.AbsentTrackNumberFiller{})
	track, trackExtras := ownable("track", "Song", "Artist", domain.Extras{})
	album, albumExtras := ownable("album", "Song", "Artist", domain.Extras{})
	other, otherExtras := ownable("track", "Other", "Artist", domain.Extras{})

	svc.StampOwnership(t.Context(), ids.UserId{}, []service.OwnableItem{track, album, other})

	if got := trackExtras.OwnedTrackID; got != "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0002" {
		t.Errorf("track owned_track_id = %v, want the owned track id", got)
	}
	if got := trackExtras.OwnedAcquisitionStatus; got != "ready" {
		t.Errorf("track owned_acquisition_status = %v, want ready", got)
	}
	if !reflect.ValueOf(*albumExtras).IsZero() || !reflect.ValueOf(*otherExtras).IsZero() {
		t.Errorf("album %v / unowned track %v must stay unstamped", *albumExtras, *otherExtras)
	}
}

func TestStampOwnership_VersionedLibraryTrackDoesNotOwnTheStudioSong(t *testing.T) {
	bg := memory.NewTracker(t)
	svc := memory.NewOwnership(t, bg, stubOwnershipReader{owned: map[string]ports.OwnedTrack{
		music.TrackIdentityKey("Song (Live)", "X"):  {TrackID: "live"},
		music.TrackIdentityKey("Song (Remix)", "X"): {TrackID: "remix"},
	}}, service.AbsentTrackNumberFiller{})
	studio, studioExtras := ownable("track", "Song", "X", domain.Extras{})
	live, liveExtras := ownable("track", "Song (Live)", "X", domain.Extras{})

	svc.StampOwnership(t.Context(), ids.UserId{}, []service.OwnableItem{studio, live})

	if !reflect.ValueOf(*studioExtras).IsZero() {
		t.Errorf("studio extras = %v, want unstamped", *studioExtras)
	}
	if got := liveExtras.OwnedTrackID; got != "live" {
		t.Errorf("live owned_track_id = %v, want live", got)
	}
}

func TestStampOwnership_MatchesByISRCAndRefusesAConflictingISRC(t *testing.T) {
	bg := memory.NewTracker(t)
	svc := memory.NewOwnership(t, bg, stubOwnershipReader{owned: map[string]ports.OwnedTrack{
		domain.OwnershipISRCKey("USRC17607839"):       {TrackID: "by-isrc", ISRC: "USRC17607839"},
		music.TrackIdentityKey("Song", "X"):           {TrackID: "other-recording", ISRC: "GBAAA0000001"},
		music.TrackIdentityKey("Respelled Song", "X"): {TrackID: "by-name"},
	}}, service.AbsentTrackNumberFiller{})
	sameRecording, sameExtras := ownable("track", "Song Retitled", "Y", domain.Extras{})
	sameRecording.ISRC = "us-rc1-76-07839"
	otherRecording, otherExtras := ownable("track", "Song", "X", domain.Extras{})
	otherRecording.ISRC = "USRC17607839x"
	unlabelled, unlabelledExtras := ownable("track", "Respelled Song", "X", domain.Extras{})
	unlabelled.ISRC = "FRZZZ0000009"

	svc.StampOwnership(t.Context(), ids.UserId{}, []service.OwnableItem{sameRecording, otherRecording, unlabelled})

	if got := sameExtras.OwnedTrackID; got != "by-isrc" {
		t.Errorf("same recording owned_track_id = %v, want by-isrc", got)
	}
	if got := otherExtras.OwnedTrackID; got != "" {
		t.Errorf("conflicting ISRC owned_track_id = %v, want unstamped", got)
	}
	if got := unlabelledExtras.OwnedTrackID; got != "by-name" {
		t.Errorf("owned track without ISRC owned_track_id = %v, want by-name", got)
	}
}

func TestStampOwnership_LookupFailureLeavesItemsUntouched(t *testing.T) {
	bg := memory.NewTracker(t)
	failing := memory.NewOwnership(t, bg, stubOwnershipReader{err: errors.New("db down")}, service.AbsentTrackNumberFiller{})
	item, extras := ownable("track", "Song", "Artist", domain.Extras{})
	failing.StampOwnership(t.Context(), ids.UserId{}, []service.OwnableItem{item})
	if !reflect.ValueOf(*extras).IsZero() {
		t.Errorf("extras = %v, want untouched after a lookup failure", *extras)
	}
}

func TestEnrichAlbumTracks_PanickingFillerIsContained(t *testing.T) {
	bg := memory.NewTracker(t)
	filler := panickingTrackNumberFiller{called: make(chan struct{})}
	svc := memory.NewOwnership(t, bg, fillableReader(), filler)
	item := fillableItem()

	done := svc.EnrichAlbumTracks(t.Context(), ids.UserId{}, []service.OwnableItem{item})

	select {
	case <-done:
	case <-timingtest.After(2 * time.Second):
		t.Fatal("track number fill never completed")
	}
	select {
	case <-filler.called:
	default:
		t.Fatal("filler was never called")
	}
}

func TestEnrichAlbumTracks_StalledFillIsAbandonedAtItsTenSecondDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bg := memory.NewTracker(t)
		filler := stallingFiller()
		svc := memory.NewOwnership(t, bg, fillableReader(), filler)
		start := clock.Now()

		<-svc.EnrichAlbumTracks(t.Context(), ids.UserId{}, []service.OwnableItem{fillableItem()})

		if elapsed := clock.Now().Sub(start); elapsed != 10*time.Second {
			t.Errorf("stalled fill returned after %v, want it abandoned at its 10s deadline", elapsed)
		}
	})
}

func TestEnrichAlbumTracks_TheSharedTrackerWaitsUntilTheFillFinishes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bg := memory.NewTracker(t)
		filler := stallingFiller()
		svc := memory.NewOwnership(t, bg, fillableReader(), filler)
		item := fillableItem()
		svc.EnrichAlbumTracks(t.Context(), ids.UserId{}, []service.OwnableItem{item})
		<-filler.entered

		drained := make(chan struct{})
		go func() { bg.Wait(); close(drained) }()

		synctest.Wait()
		select {
		case <-drained:
			t.Fatal("the tracker stopped waiting while the backfill was still writing")
		default:
		}
		close(filler.release)
		synctest.Wait()
		select {
		case <-drained:
		default:
			t.Fatal("the tracker never stopped waiting after the backfill finished")
		}
	})
}

func TestEnrichAlbumTracks_AFillTheTrackerRefusesCompletesWithoutWriting(t *testing.T) {
	bg := memory.NewTracker(t)
	if !bg.Drain(t.Context()) {
		t.Fatal("an idle tracker did not drain")
	}
	filler := panickingTrackNumberFiller{called: make(chan struct{})}
	svc := memory.NewOwnership(t, bg, fillableReader(), filler)

	select {
	case <-svc.EnrichAlbumTracks(t.Context(), ids.UserId{}, []service.OwnableItem{fillableItem()}):
	case <-timingtest.After(2 * time.Second):
		t.Fatal("a refused fill left its done channel open")
	}
	select {
	case <-filler.called:
		t.Fatal("a refused fill still wrote a track number")
	default:
	}
}

func TestEnrichAlbumTracks_NothingToFillCompletesImmediately(t *testing.T) {
	bg := memory.NewTracker(t)
	filler := panickingTrackNumberFiller{called: make(chan struct{})}
	svc := memory.NewOwnership(t, bg, stubOwnershipReader{}, filler)
	item, _ := ownable("track", "", "", domain.Extras{OwnedTrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0001"})
	item.TrackPosition = domain.TrackPosition{Disc: 1, Track: 3}

	select {
	case <-svc.EnrichAlbumTracks(t.Context(), ids.UserId{}, []service.OwnableItem{item}):
	default:
		t.Fatal("expected completion handle to be closed when nothing is pending")
	}
}

type fillWrite struct {
	trackId     string
	trackNumber int
}

type recordingTrackNumberFiller struct{ writes chan fillWrite }

func (f recordingTrackNumberFiller) FillTrackNumber(_ context.Context, _ ids.UserId, trackId ids.TrackId, trackNumber int) error {
	f.writes <- fillWrite{trackId: trackId.String(), trackNumber: trackNumber}
	return nil
}

func enrichAndCollectWrites(t *testing.T, owned ports.OwnedTrack, items ...service.OwnableItem) []fillWrite {
	t.Helper()
	bg := memory.NewTracker(t)
	filler := recordingTrackNumberFiller{writes: make(chan fillWrite, 32)}
	svc := memory.NewOwnership(t, bg, stubOwnershipReader{owned: map[string]ports.OwnedTrack{
		music.TrackIdentityKey(owned.Title, owned.Artist): owned,
	}}, filler)
	select {
	case <-svc.EnrichAlbumTracks(t.Context(), ids.UserId{}, items):
	case <-timingtest.After(2 * time.Second):
		t.Fatal("track number fill never completed")
	}
	close(filler.writes)
	var got []fillWrite
	for w := range filler.writes {
		got = append(got, w)
	}
	return got
}

func positioned(album, title string, disc, position int, isrc string) service.OwnableItem {
	item, _ := ownable("track", title, "Artist", domain.Extras{})
	item.Album, item.ISRC, item.TrackPosition = album, isrc, domain.TrackPosition{Disc: disc, Track: position}
	return item
}

func TestEnrichAlbumTracks_TwoDiscAlbumWritesTheProvidersPositionNotTheListIndex(t *testing.T) {
	owned := ports.OwnedTrack{TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0004", Title: "Bonus One", Artist: "Artist", ISRC: "USRC17607839", Album: "Deluxe"}

	got := enrichAndCollectWrites(t, owned,
		positioned("Deluxe", "Song A", 1, 1, "USRC10000001"),
		positioned("Deluxe", "Song B", 1, 2, "USRC10000002"),
		positioned("Deluxe", "Bonus One", 2, 1, "USRC17607839"),
	)

	if len(got) != 1 || got[0] != (fillWrite{trackId: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0004", trackNumber: 1}) {
		t.Errorf("writes = %v, want only the disc 2 track = 1", got)
	}
}

func TestEnrichAlbumTracks_AMalformedOwnedTrackIdIsNeverFilled(t *testing.T) {
	owned := ports.OwnedTrack{TrackID: "not-a-uuid", Title: "Song", Artist: "Artist", ISRC: "USRC17607839", Album: "Album"}

	got := enrichAndCollectWrites(t, owned, positioned("Album", "Song", 1, 3, "USRC17607839"))

	if len(got) != 0 {
		t.Errorf("writes = %v, want none for an id that is not a track id", got)
	}
}

func TestEnrichAlbumTracks_CompilationPageWritesNothingOntoAStudioAlbumTrack(t *testing.T) {
	owned := ports.OwnedTrack{TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0005", Title: "Hit", Artist: "Artist", ISRC: "USRC17607839", Album: "Studio Album"}

	got := enrichAndCollectWrites(t, owned, positioned("Greatest Hits", "Hit", 1, 9, "USRC17607839"))

	if len(got) != 0 {
		t.Errorf("writes = %v, want none", got)
	}
}

func TestEnrichAlbumTracks_NoWriteWithoutAnISRCMatchOrProviderPosition(t *testing.T) {
	owned := ports.OwnedTrack{TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0002", Title: "Song", Artist: "Artist", ISRC: "USRC17607839", Album: "Album"}
	cases := map[string]service.OwnableItem{
		"other isrc":       positioned("Album", "Song", 1, 3, "GBAYE0000001"),
		"no isrc":          positioned("Album", "Song", 1, 3, ""),
		"no position":      positioned("Album", "Song", 0, 0, "USRC17607839"),
		"page album empty": positioned("", "Song", 1, 3, "USRC17607839"),
	}
	for name, item := range cases {
		if got := enrichAndCollectWrites(t, owned, item); len(got) != 0 {
			t.Errorf("%s: writes = %v, want none", name, got)
		}
	}
	albumless := ports.OwnedTrack{TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0003", Title: "Song", Artist: "Artist", ISRC: "USRC17607839"}
	for name, pageAlbum := range map[string]string{"owned album empty, page album empty": "", "owned album empty, page album named": "Album"} {
		if got := enrichAndCollectWrites(t, albumless, positioned(pageAlbum, "Song", 1, 3, "USRC17607839")); len(got) != 0 {
			t.Errorf("%s: writes = %v, want none", name, got)
		}
	}
}

func typedItem(album, title string, position domain.TrackPosition, isrc string) service.OwnableItem {
	item, _ := ownable("track", title, "Artist", domain.Extras{})
	item.Album, item.ISRC, item.TrackPosition = album, isrc, position
	return item
}

func TestEnrichAlbumTracks_WritesTheTypedTrackPositionOfTheISRCMatch(t *testing.T) {
	owned := ports.OwnedTrack{TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0004", Title: "Bonus One", Artist: "Artist", ISRC: "USRC17607839", Album: "Deluxe"}

	got := enrichAndCollectWrites(t, owned,
		typedItem("Deluxe", "Song A", domain.TrackPosition{Disc: 1, Track: 1}, "USRC10000001"),
		typedItem("Deluxe", "Bonus One", domain.TrackPosition{Disc: 2, Track: 4}, "usrc-1760-7839"),
	)

	if len(got) != 1 || got[0] != (fillWrite{trackId: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0004", trackNumber: 4}) {
		t.Errorf("writes = %v, want only the disc 2 track = 4", got)
	}
}

func TestEnrichAlbumTracks_NoTypedWriteWithoutAPositionOrAnISRCMatch(t *testing.T) {
	owned := ports.OwnedTrack{TrackID: "0b1f4c0e-6f3a-4a52-9a53-5f0c7a1d0002", Title: "Song", Artist: "Artist", ISRC: "USRC17607839", Album: "Album"}
	cases := map[string]service.OwnableItem{
		"unknown position": typedItem("Album", "Song", domain.TrackPosition{}, "USRC17607839"),
		"other isrc":       typedItem("Album", "Song", domain.TrackPosition{Disc: 1, Track: 3}, "GBAYE0000001"),
		"no isrc":          typedItem("Album", "Song", domain.TrackPosition{Disc: 1, Track: 3}, ""),
	}
	for name, item := range cases {
		if got := enrichAndCollectWrites(t, owned, item); len(got) != 0 {
			t.Errorf("%s: writes = %v, want none", name, got)
		}
	}
}

func TestNewOwnershipEnrichmentService_RefusesAMissingCollaborator(t *testing.T) {
	bg := memory.NewTracker(t)
	tests := []struct {
		name   string
		bg     *background.Tracker
		reader ports.OwnershipReader
		filler ports.TrackNumberFiller
	}{
		{"background tracker", nil, stubOwnershipReader{}, service.AbsentTrackNumberFiller{}},
		{"ownership reader", bg, nil, service.AbsentTrackNumberFiller{}},
		{"track number filler", bg, stubOwnershipReader{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := service.NewOwnershipEnrichmentService(tt.bg, tt.reader, tt.filler)

			if svc != nil || !errors.Is(err, domain.ErrOwnershipCollaboratorRequired) {
				t.Fatalf("got (%v, %v), want a refusal wrapping inlibrary.ErrCollaboratorRequired", svc, err)
			}
		})
	}
}
