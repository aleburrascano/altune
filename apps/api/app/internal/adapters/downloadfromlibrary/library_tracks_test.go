package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/download"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	librarydoor "altune/api/library"

	"github.com/jackc/pgx/v5"
)

const ledgerCASAttempts = 5

type fakeStore struct {
	tracks    map[librarydoor.TrackId]*librarydoor.Track
	updates   []int
	refusals  []int
	refuseErr error
	listErr   error
	gets      int
	conflicts int
	alongside database.TxWork
}

type discardingStager struct{}

func (discardingStager) Stage([]download.PipelineEvent) database.Step {
	return database.StepOf(database.NoTxWork)
}

func discardEvents() downloadfromlibrary.EventStager { return discardingStager{} }

func noStep() database.Step { return database.StepOf(database.NoTxWork) }

func newLibraryTracks(store downloadfromlibrary.TrackStore) *downloadfromlibrary.LibraryTracks {
	return downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: store, Now: clock.Now, IDs: ids.Real, Outbox: discardEvents()})
}

type spyStager struct{ staged [][]download.PipelineEvent }

func (s *spyStager) Stage(events []download.PipelineEvent) database.Step {
	s.staged = append(s.staged, events)
	return database.StepOf(func(context.Context, pgx.Tx) error { return nil })
}

func newFakeStore(tracks ...*librarydoor.Track) *fakeStore {
	s := &fakeStore{tracks: map[librarydoor.TrackId]*librarydoor.Track{}}
	for _, t := range tracks {
		s.tracks[t.ID()] = t
	}
	return s
}

func storedTrack(t *testing.T, s *fakeStore, id librarydoor.TrackId) *librarydoor.Track {
	t.Helper()
	got, ok := s.tracks[id]
	if !ok || got == nil {
		t.Fatalf("track %v not stored", id)
	}
	return got
}

func (s *fakeStore) GetByID(_ context.Context, id librarydoor.TrackId, userId ids.UserId) (*librarydoor.Track, error) {
	s.gets++
	t, ok := s.tracks[id]
	if !ok || t.UserId() != userId {
		return nil, librarydoor.ErrTrackNotFound
	}
	cp := *t
	return &cp, nil
}

func (s *fakeStore) UpdateFenced(ctx context.Context, track *librarydoor.Track, guard librarydoor.WriteGuard, alongside database.TxWork) error {
	s.alongside = alongside
	if cur, ok := s.tracks[track.ID()]; ok && cur != nil && guard.Fence > 0 && cur.AcquisitionFence() > 0 && cur.AcquisitionFence() != guard.Fence {
		return librarydoor.ErrTrackFenceSuperseded
	}
	return s.Update(ctx, track, guard.Version)
}

func (s *fakeStore) Update(_ context.Context, track *librarydoor.Track, expectedVersion int) error {
	s.updates = append(s.updates, expectedVersion)
	if s.conflicts > 0 {
		s.conflicts--
		return librarydoor.ErrTrackVersionConflict
	}
	cur, ok := s.tracks[track.ID()]
	if !ok || cur == nil {
		return librarytest.ErrTrackMissing
	}
	if cur.Version() != expectedVersion {
		return librarydoor.ErrTrackVersionConflict
	}
	cp := *track
	cp.RecordVersion(expectedVersion + 1)
	s.tracks[track.ID()] = &cp
	return nil
}

func (s *fakeStore) Requeue(context.Context, librarydoor.TrackId) error {
	return nil
}

func (s *fakeStore) RefuseAcquisition(_ context.Context, _ librarydoor.TrackId, _ ids.UserId, fence int) error {
	s.refusals = append(s.refusals, fence)
	return s.refuseErr
}

func (s *fakeStore) ListByIDs(_ context.Context, userId ids.UserId, trackIDs []librarydoor.TrackId) ([]*librarydoor.Track, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	var found []*librarydoor.Track
	for _, id := range trackIDs {
		if track, ok := s.tracks[id]; ok && track.UserId() == userId {
			found = append(found, track)
		}
	}
	return found, nil
}

func (s *fakeStore) RequeueStep([]librarydoor.TrackId) database.TxWork {
	return database.NoTxWork
}

func (s *fakeStore) AudioRefInUse(context.Context, string, librarydoor.TrackId) (bool, error) {
	return false, nil
}

func newTrack(t *testing.T, version int) (*librarydoor.Track, ids.UserId) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle("Title"), librarytest.WithArtist("Artist"))
	track.RecordVersion(version)
	return track, userId
}

func TestNamesOf_GivesTheTitleAndArtistOfThePersonsOwnTracksOnly(t *testing.T) {
	owner, other := ids.NewUserId(ids.Real()), ids.NewUserId(ids.Real())
	mine := librarytest.Track(t, librarytest.WithUser(owner), librarytest.WithTitle("First Light"), librarytest.WithArtist("Ada Artist"))
	theirs := librarytest.Track(t, librarytest.WithUser(other), librarytest.WithTitle("Not Yours"), librarytest.WithArtist("Ada Artist"))

	got, err := newLibraryTracks(newFakeStore(mine, theirs)).NamesOf(t.Context(), owner, []ids.TrackId{mine.ID(), theirs.ID()})

	want := map[ids.TrackId]download.TrackName{mine.ID(): {Title: "First Light", Artist: "Ada Artist"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("NamesOf = %v, %v, want %v", got, err, want)
	}
}

func TestNamesOf_AStoreErrorIsReturned(t *testing.T) {
	store := newFakeStore()
	store.listErr = librarydoor.ErrDBTransient

	got, err := newLibraryTracks(store).NamesOf(t.Context(), ids.NewUserId(ids.Real()), []ids.TrackId{ids.NewTrackId()})

	if !errors.Is(err, librarydoor.ErrDBTransient) {
		t.Errorf("NamesOf = %v, %v, want ErrDBTransient", got, err)
	}
}

type nothingStore struct{ *fakeStore }

func (nothingStore) GetByID(context.Context, librarydoor.TrackId, ids.UserId) (*librarydoor.Track, error) {
	var none *librarydoor.Track
	var noError error
	return none, noError
}

func TestGetReportsAStoreThatAnswersNothingAsErrTrackNotFound(t *testing.T) {
	ledger := newLibraryTracks(nothingStore{newFakeStore()})

	got, err := ledger.Get(t.Context(), ids.NewTrackId(), ids.NewUserId(ids.Real()))

	if got != nil || !errors.Is(err, download.ErrTrackNotFound) {
		t.Fatalf("Get = %+v, %v; want ErrTrackNotFound and no snapshot", got, err)
	}
}

func TestGetMapsFieldsAndReportsAMissingTrackAsErrTrackNotFound(t *testing.T) {
	track, userId := newTrack(t, 3)
	isrc := "USRC17607839"
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.ISRC = &isrc })
	if err := track.MarkReady("ref-1", ids.Real); err != nil {
		t.Fatal(err)
	}
	ledger := newLibraryTracks(newFakeStore(track))

	snap, err := ledger.Get(t.Context(), track.ID(), userId)
	if err != nil {
		t.Fatal(err)
	}
	if snap == nil {
		t.Fatal("want snapshot, got nil")
	}
	if snap.ID != track.ID() || snap.UserId != userId || snap.Title != "Title" || snap.Artist != "Artist" || snap.Album != "Album" {
		t.Fatalf("identity fields not mapped: %+v", snap)
	}
	if snap.ISRC == nil || string(*snap.ISRC) != isrc || snap.AudioRef == nil || *snap.AudioRef != "ref-1" {
		t.Fatalf("optional fields not mapped: %+v", snap)
	}
	if snap.Status != music.AcquisitionReady || !snap.Streamable || snap.Version != 3 {
		t.Fatalf("status/streamable/version not mapped: %+v", snap)
	}

	missing, err := ledger.Get(t.Context(), librarytest.NewTrackId(), userId)
	if !errors.Is(err, download.ErrTrackNotFound) || missing != nil {
		t.Fatalf("want ErrTrackNotFound for a missing track, got %v, %v", missing, err)
	}
}

func TestGet_LoadsAnISRCAndAnAudioRefThatNoRuleWouldAccept(t *testing.T) {
	track, userId := newTrack(t, 3)
	oddISRC, oddRef := " us-rc1 ", "//odd ref//"
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.ISRC, s.AudioRef = &oddISRC, &oddRef })

	snap, err := newLibraryTracks(newFakeStore(track)).Get(t.Context(), track.ID(), userId)
	if err != nil {
		t.Fatal(err)
	}

	if snap.ISRC == nil || string(*snap.ISRC) != oddISRC || snap.AudioRef == nil || string(*snap.AudioRef) != oddRef {
		t.Errorf("snapshot = ISRC %v, audio ref %v, want %q and %q as stored", snap.ISRC, snap.AudioRef, oddISRC, oddRef)
	}
}

func TestGet_CarriesEveryFactOfTheTrackThatTheSnapshotHolds(t *testing.T) {
	id := librarytest.NewTrackId()
	userId := ids.NewUserId(ids.Real())
	mbid, explicit := "5b11f4ce-a62d-471e-81fc-a69a8278c7da", true
	libraryMBID := librarydoor.MBID(mbid)
	downloadMBID := download.MBID(mbid)
	catalogLength, storedLength := 226.0, 224.5
	isrc, year, number := "USRC17607839", 1997, 7
	albumArtist, genre, audioRef, sourceURL := "Bran Van 3000", "Trip hop", "ref-1", "https://example.test/a"
	downloadISRC, downloadRef := download.ISRC(isrc), download.AudioRef(audioRef)
	evidence := json.RawMessage(`{"grade": "B", "verdict": "hard", "source_kbps": 96}`)
	sources := []librarydoor.CatalogSource{{Provider: "deezer", ExternalID: "42", URL: "https://deezer.example/42"}}
	track := librarytest.RestoreTrack(librarytest.TrackSnapshot{
		ID: id, UserId: userId, Title: "Drinking in L.A.", Artist: "Bran Van 3000", Album: "Glee",
		Duration: music.KnownTrackLength(storedLength), CatalogDuration: music.KnownTrackLength(catalogLength), CatalogMBID: &libraryMBID, CatalogExplicit: &explicit,
		CatalogSources: sources, ISRC: &isrc, Year: &year, TrackNumber: &number, AlbumArtist: &albumArtist, Genre: &genre,
		AudioRef: &audioRef, AudioSourceURL: &sourceURL, EvidenceJSON: evidence,
		DownloadStatus: music.AcquisitionReady, Version: 9,
	})

	got, err := newLibraryTracks(newFakeStore(track)).Get(t.Context(), id, userId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	want := &download.TrackSnapshot{
		ID: id, UserId: userId, Title: "Drinking in L.A.", Artist: "Bran Van 3000", Album: "Glee",
		CatalogDuration: music.KnownTrackLength(catalogLength), CatalogMBID: &downloadMBID, CatalogExplicit: &explicit,
		CatalogSources: []download.CatalogSource{{Provider: "deezer", ExternalID: "42", URL: "https://deezer.example/42"}},
		ISRC:           &downloadISRC, Year: &year, TrackNumber: &number, AlbumArtist: &albumArtist, Genre: &genre,
		AudioRef: &downloadRef, AudioSourceURL: &sourceURL, StoredDuration: music.KnownTrackLength(storedLength),
		Status: music.AcquisitionReady, Streamable: true, Version: 9,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("snapshot =\n  %+v\nwant\n  %+v", got, want)
	}
	for i := 0; i < reflect.TypeOf(*want).NumField(); i++ {
		if name := reflect.TypeOf(*want).Field(i).Name; name != "RejectedSourceKeys" && name != "Evidence" && reflect.ValueOf(*want).Field(i).IsZero() {
			t.Errorf("the test leaves %s empty, so it cannot show the field arrives", name)
		}
	}
}

func TestGetMapsEveryLibraryDownloadStatus(t *testing.T) {
	for _, status := range music.AcquisitionStatuses() {
		track, userId := newTrack(t, 1)
		librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.DownloadStatus = status })
		ledger := newLibraryTracks(newFakeStore(track))

		snap, err := ledger.Get(t.Context(), track.ID(), userId)
		if err != nil {
			t.Fatalf("library status %q has no acquisition status: %v", status, err)
		}
		if snap.Status != status {
			t.Errorf("library status %q arrives as %v, want it unchanged", status, snap.Status)
		}
	}
}

func TestCompleteMarksPendingTrackReady(t *testing.T) {
	track, userId := newTrack(t, 4)
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	err := ledger.Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{
		AudioRef:   "ref-1",
		Duration:   trackLength(t, 215.5),
		Provenance: music.ProvenanceVerified,
		SourceURL:  "https://example.test/a",
		Confidence: 0.9,
		Evidence:   &download.AcquisitionEvidence{Grade: "A", Verdict: "hard"},
	}, noStep())
	if err != nil {
		t.Fatal(err)
	}
	if len(store.updates) != 1 || store.updates[0] != 4 {
		t.Fatalf("want one update at version 4, got %v", store.updates)
	}
	got := storedTrack(t, store, track.ID())
	if got.DownloadStatus() != music.AcquisitionReady || got.AudioRef() == nil || *got.AudioRef() != "ref-1" {
		t.Fatalf("track not ready: %+v", got)
	}
	if got.Duration().Seconds() != 215.5 {
		t.Fatalf("duration not set: %v", got.Duration().Seconds())
	}
	if got.DownloadProvenance() == nil || *got.DownloadProvenance() != string(music.ProvenanceVerified) {
		t.Fatalf("provenance not set: %v", got.DownloadProvenance())
	}
	if got.AudioSourceURL() == nil || *got.AudioSourceURL() != "https://example.test/a" {
		t.Fatalf("source url not set: %v", got.AudioSourceURL())
	}
	if got.ConfidenceScore() == nil || *got.ConfidenceScore() != 0.9 || string(got.EvidenceJSON()) != `{"verdict":"hard","acoustid_score":0,"duration_delta_seconds":null,"channel":"","qualifiers":null,"resolved":false,"source_title":"","isrc_source":"","source_kind":"","pipeline_generation":0,"grade":"A"}` {
		t.Fatalf("confidence not set: %v %s", got.ConfidenceScore(), got.EvidenceJSON())
	}
}

func TestCompleteWithReplaceAudioReplacesReadyTrack(t *testing.T) {
	track, userId := newTrack(t, 1)
	if err := track.MarkReady("old-ref", ids.Real); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	if err := ledger.Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "new-ref", ReplaceAudio: true}, noStep()); err != nil {
		t.Fatal(err)
	}
	got := storedTrack(t, store, track.ID())
	if got.AudioRef() == nil || *got.AudioRef() != "new-ref" || got.DownloadStatus() != music.AcquisitionReady {
		t.Fatalf("audio not replaced: %+v", got)
	}
}

func TestCompleteOnFailedTrackIsIllegalTransition(t *testing.T) {
	track, userId := newTrack(t, 1)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	err := ledger.Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", ReplaceAudio: true}, noStep())
	if !errors.Is(err, music.ErrIllegalAcquisitionTransition) {
		t.Fatalf("want ErrIllegalTransition, got %v", err)
	}
	if !errors.Is(err, music.ErrIllegalAcquisitionTransition) {
		t.Fatalf("want domain cause preserved, got %v", err)
	}
	if len(store.updates) != 0 {
		t.Fatalf("no update expected, got %v", store.updates)
	}
	if store.gets != 1 {
		t.Fatalf("want exactly 1 load, got %d", store.gets)
	}
}

func TestRevertAtUpdateConflictIsNotRetried(t *testing.T) {
	track, userId := newTrack(t, 5)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)
	store.conflicts = 1
	ledger := newLibraryTracks(store)

	err := ledger.RevertAt(t.Context(), download.TrackSnapshot{ID: track.ID(), UserId: userId, Version: 5})
	if !errors.Is(err, librarydoor.ErrTrackVersionConflict) {
		t.Fatalf("want conflict, got %v", err)
	}
	if len(store.updates) != 1 || store.gets != 1 {
		t.Fatalf("want one load and one update, got %d loads %v updates", store.gets, store.updates)
	}
}

func TestMissingTrackReturnsNotFound(t *testing.T) {
	_, userId := newTrack(t, 1)
	ledger := newLibraryTracks(newFakeStore())

	err := ledger.Fail(t.Context(), download.TrackClaim{TrackID: librarytest.NewTrackId(), UserID: userId, Number: download.NoClaim}, "boom")
	if !errors.Is(err, download.ErrTrackNotFound) {
		t.Fatalf("want ErrTrackNotFound, got %v", err)
	}
}

type deletedBeforeWriteStore struct{ *fakeStore }

func (deletedBeforeWriteStore) UpdateFenced(context.Context, *librarydoor.Track, librarydoor.WriteGuard, database.TxWork) error {
	return fmt.Errorf("update track: %w", librarydoor.ErrTrackNotFound)
}

func TestTrackDeletedBetweenLoadAndWriteReturnsNotFound(t *testing.T) {
	track, userId := newTrack(t, 1)
	ledger := newLibraryTracks(deletedBeforeWriteStore{newFakeStore(track)})

	err := ledger.Fail(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, "boom")
	if !errors.Is(err, download.ErrTrackNotFound) {
		t.Fatalf("want download.ErrTrackNotFound for a track deleted before the write, got %v", err)
	}
}

func (deletedBeforeWriteStore) Update(context.Context, *librarydoor.Track, int) error {
	return fmt.Errorf("update track: %w", librarydoor.ErrTrackNotFound)
}

func TestRevertAtOfATrackDeletedBetweenLoadAndWriteReturnsNotFound(t *testing.T) {
	track, userId := newTrack(t, 5)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	ledger := newLibraryTracks(deletedBeforeWriteStore{newFakeStore(track)})

	err := ledger.RevertAt(t.Context(), download.TrackSnapshot{ID: track.ID(), UserId: userId, Version: 5})
	if !errors.Is(err, download.ErrTrackNotFound) {
		t.Fatalf("want download.ErrTrackNotFound for a track deleted before the write, got %v", err)
	}
}

func TestRevertAtMissingTrackReturnsNotFound(t *testing.T) {
	_, userId := newTrack(t, 1)
	ledger := newLibraryTracks(newFakeStore())

	err := ledger.RevertAt(t.Context(), download.TrackSnapshot{ID: librarytest.NewTrackId(), UserId: userId, Version: 1})
	if !errors.Is(err, download.ErrTrackNotFound) {
		t.Fatalf("want download.ErrTrackNotFound, got %v", err)
	}
}

func TestFailTransition(t *testing.T) {
	track, userId := newTrack(t, 1)
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	if err := ledger.Fail(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, "boom"); err != nil {
		t.Fatal(err)
	}
	if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionFailed {
		t.Fatalf("want failed, got %v", got.DownloadStatus())
	}
}

func TestVersionConflictIsRetried(t *testing.T) {
	track, userId := newTrack(t, 2)
	store := newFakeStore(track)
	store.conflicts = 1
	ledger := newLibraryTracks(store)

	if err := ledger.Fail(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, "boom"); err != nil {
		t.Fatal(err)
	}
	if len(store.updates) != 2 {
		t.Fatalf("want 2 update attempts, got %v", store.updates)
	}
	if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionFailed {
		t.Fatalf("want failed, got %v", got.DownloadStatus())
	}
}

func TestVersionConflictExhaustsAttempts(t *testing.T) {
	track, userId := newTrack(t, 2)
	store := newFakeStore(track)
	store.conflicts = 100
	ledger := newLibraryTracks(store)

	err := ledger.Fail(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, "boom")
	if !errors.Is(err, librarydoor.ErrTrackVersionConflict) {
		t.Fatalf("want conflict, got %v", err)
	}
	if len(store.updates) != ledgerCASAttempts {
		t.Fatalf("want %d attempts, got %d", ledgerCASAttempts, len(store.updates))
	}
}

func TestRevertAtStaleVersionReturnsConflictWithoutRetry(t *testing.T) {
	track, userId := newTrack(t, 5)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	err := ledger.RevertAt(t.Context(), download.TrackSnapshot{ID: track.ID(), UserId: userId, Version: 4})
	if !errors.Is(err, librarydoor.ErrTrackVersionConflict) {
		t.Fatalf("want conflict, got %v", err)
	}
	if len(store.updates) != 0 {
		t.Fatalf("no update expected, got %v", store.updates)
	}
}

func TestRevertAtRevertsAtSnapshotVersion(t *testing.T) {
	track, userId := newTrack(t, 5)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	if err := ledger.RevertAt(t.Context(), download.TrackSnapshot{ID: track.ID(), UserId: userId, Version: 5}); err != nil {
		t.Fatal(err)
	}
	if len(store.updates) != 1 || store.updates[0] != 5 {
		t.Fatalf("want one update at version 5, got %v", store.updates)
	}
	if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionPending {
		t.Fatalf("want pending, got %v", got.DownloadStatus())
	}
}

func completeWithAudioLength(t *testing.T, catalogSeconds, audioSeconds float64) *librarydoor.Track {
	t.Helper()
	track, userId := newTrack(t, 1)
	track.SetCatalogDuration(trackLength(t, catalogSeconds))
	store := newFakeStore(track)
	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, audioSeconds)}, noStep())
	if err != nil {
		t.Fatal(err)
	}
	return storedTrack(t, store, track.ID())
}

func TestCompleteKeepsTheCatalogLengthBesideTheFileLength(t *testing.T) {
	got := completeWithAudioLength(t, 235, 137)

	if got.CatalogDuration().Seconds() != 235 {
		t.Errorf("catalog length = %v, want 235", got.CatalogDuration().Seconds())
	}
	if got.Duration().Seconds() != 137 {
		t.Errorf("file length = %v, want 137", got.Duration().Seconds())
	}
}

func TestGetNeverAimsAtTheLastMeasuredFile(t *testing.T) {
	track, userId := newTrack(t, 1)
	track.SetDuration(trackLength(t, 112))

	snap, err := newLibraryTracks(newFakeStore(track)).Get(t.Context(), track.ID(), userId)
	if err != nil {
		t.Fatal(err)
	}
	if snap == nil {
		t.Fatal("want snapshot, got nil")
	}

	if snap.CatalogDuration.Known() {
		t.Errorf("target length = %v, want none: the measured file length is not a target", snap.CatalogDuration.Seconds())
	}
	if snap.StoredDuration.Seconds() != 112 {
		t.Errorf("StoredDuration = %v, want the measured 112", snap.StoredDuration.Seconds())
	}
}

func TestGetAimsADownloadAtTheCatalogLengthNotTheStoredFile(t *testing.T) {
	tests := []struct {
		name    string
		catalog float64
		want    float64
	}{
		{"catalog length known", 235, 235},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track, userId := newTrack(t, 1)
			track.SetCatalogDuration(trackLength(t, tt.catalog))
			track.SetDuration(trackLength(t, 137))
			snap, err := newLibraryTracks(newFakeStore(track)).Get(t.Context(), track.ID(), userId)
			if err != nil {
				t.Fatal(err)
			}
			if snap.CatalogDuration.Seconds() != tt.want {
				t.Fatalf("target length = %v, want %v", snap.CatalogDuration.Seconds(), tt.want)
			}
		})
	}
}

func TestCompleteFlagsAudioOffTheCatalogLengthBeyondTheTolerance(t *testing.T) {
	tests := []struct {
		name     string
		catalog  float64
		audio    float64
		wantFlag bool
	}{
		{name: "short by more than the default", catalog: 235, audio: 137, wantFlag: true},
		{name: "long by more than the default", catalog: 125, audio: 172, wantFlag: true},
		{name: "exactly at the allowance", catalog: 200, audio: 205, wantFlag: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := completeWithAudioLength(t, tt.catalog, tt.audio)

			if got.AudioLengthMismatch() != tt.wantFlag {
				t.Errorf("AudioLengthMismatch = %v, want %v", got.AudioLengthMismatch(), tt.wantFlag)
			}
		})
	}
}

func TestComplete_FlagsAMismatchOutsideTheAuthoritativeWindow(t *testing.T) {
	tests := []struct {
		name     string
		catalog  float64
		audio    float64
		wantFlag bool
	}{
		{name: "400 s track 11 s off is inside 3%", catalog: 400, audio: 411, wantFlag: false},
		{name: "400 s track 13 s off is outside 3%", catalog: 400, audio: 413, wantFlag: true},
		{name: "200 s track 8 s off is outside the 5 s slack", catalog: 200, audio: 208, wantFlag: true},
		{name: "200 s track 5 s short is inside", catalog: 200, audio: 195, wantFlag: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := completeWithAudioLength(t, tt.catalog, tt.audio)

			if got.AudioLengthMismatch() != tt.wantFlag {
				t.Errorf("AudioLengthMismatch = %v, want %v", got.AudioLengthMismatch(), tt.wantFlag)
			}
		})
	}
}

func TestCompleteDoesNotFlagATrackWithoutACatalogLength(t *testing.T) {
	track, userId := newTrack(t, 1)
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 137)}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	if storedTrack(t, store, track.ID()).AudioLengthMismatch() {
		t.Error("a track with no catalog length must not be flagged")
	}
}

func TestCompleteClearsTheFlagWhenReplacementAudioMatches(t *testing.T) {
	track, userId := newTrack(t, 1)
	track.SetCatalogDuration(trackLength(t, 235))
	if err := track.MarkReady("old", ids.Real); err != nil {
		t.Fatal(err)
	}
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AudioLengthMismatch = true })
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "new", ReplaceAudio: true, Duration: trackLength(t, 236)}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	if storedTrack(t, store, track.ID()).AudioLengthMismatch() {
		t.Error("flag must clear once the replacement audio is in tolerance")
	}
}

func TestCompletePersistsTheResolvedISRCOnlyWhenTheTrackHasNone(t *testing.T) {
	existing := "USUM71100001"
	tests := []struct {
		name string
		have *string
		got  string
		want string
	}{
		{name: "adopts the resolved isrc", have: nil, got: "GBAYE0601498", want: "GBAYE0601498"},
		{name: "keeps the isrc the track has", have: &existing, got: "GBAYE0601498", want: existing},
		{name: "ignores an empty resolution", have: nil, got: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track, userId := newTrack(t, 1)
			librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.ISRC = tt.have })
			store := newFakeStore(track)

			err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", ISRC: download.ISRC(tt.got)}, noStep())
			if err != nil {
				t.Fatal(err)
			}

			stored := storedTrack(t, store, track.ID()).ISRC()
			switch {
			case tt.want == "" && stored != nil:
				t.Errorf("ISRC = %q, want none", *stored)
			case tt.want != "" && (stored == nil || *stored != tt.want):
				t.Errorf("ISRC = %v, want %q", stored, tt.want)
			}
		})
	}
}

func TestGetExposesTheCatalogIdentity(t *testing.T) {
	track, userId := newTrack(t, 1)
	mbid := librarydoor.MBID("5b11f4ce-a62d-471e-81fc-a69a8278c7da")
	explicit := true
	sources := []librarydoor.CatalogSource{{Provider: "deezer", ExternalID: "42"}}
	if err := track.SetCatalogIdentity(&mbid, &explicit, sources); err != nil {
		t.Fatal(err)
	}
	track.SetCatalogDuration(trackLength(t, 226))

	snap, err := newLibraryTracks(newFakeStore(track)).Get(t.Context(), track.ID(), userId)
	if err != nil || snap == nil {
		t.Fatalf("Get = %v, %v", snap, err)
	}
	if snap.CatalogMBID == nil || *snap.CatalogMBID != download.MBID(mbid) {
		t.Errorf("CatalogMBID = %v, want %q", snap.CatalogMBID, mbid)
	}
	if snap.CatalogExplicit == nil || !*snap.CatalogExplicit {
		t.Errorf("CatalogExplicit = %v, want true", snap.CatalogExplicit)
	}
	if len(snap.CatalogSources) != 1 || snap.CatalogSources[0] != (download.CatalogSource{Provider: "deezer", ExternalID: "42"}) {
		t.Errorf("CatalogSources = %+v", snap.CatalogSources)
	}
	if snap.CatalogDuration.Seconds() != 226 {
		t.Errorf("CatalogDuration = %v, want 226", snap.CatalogDuration.Seconds())
	}
}

func TestGetKeepsTheMeasuredFileLengthBesideTheCatalogLength(t *testing.T) {
	track, userId := newTrack(t, 1)
	measured, catalog := trackLength(t, 112), trackLength(t, 128)
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) {
		s.Duration = measured
		s.CatalogDuration = catalog
	})
	ledger := newLibraryTracks(newFakeStore(track))

	snap, err := ledger.Get(t.Context(), track.ID(), userId)
	if err != nil {
		t.Fatal(err)
	}
	if snap == nil {
		t.Fatal("want snapshot, got nil")
	}
	if snap.StoredDuration.Seconds() != 112 {
		t.Fatalf("StoredDuration = %v, want the measured 112 not the catalog 128", snap.StoredDuration.Seconds())
	}
	if snap.CatalogDuration.Seconds() != 128 {
		t.Fatalf("CatalogDuration = %v, want the catalog target 128", snap.CatalogDuration.Seconds())
	}
}

func TestGetExposesThePickedSourceURL(t *testing.T) {
	track, userId := newTrack(t, 1)
	const pick = "https://soundcloud.com/artist/track"
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) {
		s.CatalogSources = []librarydoor.CatalogSource{{Provider: "soundcloud", ExternalID: pick, URL: pick}}
	})

	snap, err := newLibraryTracks(newFakeStore(track)).Get(t.Context(), track.ID(), userId)
	if err != nil || snap == nil {
		t.Fatalf("Get: %v, %v", snap, err)
	}
	want := []download.CatalogSource{{Provider: "soundcloud", ExternalID: pick, URL: pick}}
	if !reflect.DeepEqual(snap.CatalogSources, want) {
		t.Errorf("CatalogSources = %+v, want %+v", snap.CatalogSources, want)
	}
}

func TestTrackLedger_CompleteWithAStaleClaimIsLeaseLost(t *testing.T) {
	track, userId := newTrack(t, 4)
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = 3 })
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	err := ledger.Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: 2}, download.Completion{AudioRef: "ref-1"}, noStep())

	if !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("err = %v, want ErrLeaseLost", err)
	}
	if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionPending || len(store.updates) != 0 {
		t.Errorf("status = %v, updates = %v, want the track untouched", got.DownloadStatus(), store.updates)
	}
}

func TestTrackLedger_FailWithAStaleClaimIsLeaseLost(t *testing.T) {
	track, userId := newTrack(t, 1)
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = 3 })
	store := newFakeStore(track)
	ledger := newLibraryTracks(store)

	failErr := ledger.Fail(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: 2}, "boom")

	if !errors.Is(failErr, download.ErrLeaseLost) {
		t.Fatalf("Fail = %v, want ErrLeaseLost", failErr)
	}
	if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionPending || len(store.updates) != 0 {
		t.Errorf("status = %v, updates = %v, want the track untouched", got.DownloadStatus(), store.updates)
	}
}

func TestTrackLedger_WritesThatOwnTheLeaseOrDeclareNoClaimGoThrough(t *testing.T) {
	cases := []struct {
		name    string
		held    download.ClaimNumber
		current int
	}{
		{"the held claim is the track's", 3, 3},
		{"no claim is declared", download.NoClaim, 3},
		{"the track tracks no lease", 3, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			track, userId := newTrack(t, 1)
			librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = tc.current })
			store := newFakeStore(track)

			err := newLibraryTracks(store).Fail(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: tc.held}, "boom")
			if err != nil {
				t.Fatal(err)
			}
			if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionFailed {
				t.Errorf("status = %v, want failed", got.DownloadStatus())
			}
		})
	}
}

func TestTrackLedger_AClaimBetweenReadAndUpdateShutsOutTheWriter(t *testing.T) {
	track, userId := newTrack(t, 1)
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = 2 })
	store := &reclaimingStore{fakeStore: newFakeStore(track)}

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: 2}, download.Completion{AudioRef: "ref-1"}, noStep())

	if !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("err = %v, want ErrLeaseLost from the write under an old claim", err)
	}
	if got := storedTrack(t, store.fakeStore, track.ID()); got.DownloadStatus() != music.AcquisitionPending {
		t.Errorf("status = %v, want pending", got.DownloadStatus())
	}
}

type reclaimingStore struct {
	*fakeStore
	reclaimed bool
}

func (s *reclaimingStore) UpdateFenced(ctx context.Context, track *librarydoor.Track, guard librarydoor.WriteGuard, alongside database.TxWork) error {
	if s.reclaimed {
		return s.fakeStore.UpdateFenced(ctx, track, guard, alongside)
	}
	s.reclaimed = true
	stored, ok := s.tracks[track.ID()]
	if !ok || stored == nil {
		return librarytest.ErrTrackMissing
	}
	current := *stored
	librarytest.AmendTrack(&current, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence++ })
	s.tracks[track.ID()] = &current
	return s.fakeStore.UpdateFenced(ctx, track, guard, alongside)
}

func TestTrackLedger_AClaimAheadOfTheTracksIsAlsoLeaseLost(t *testing.T) {
	track, userId := newTrack(t, 1)
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = 3 })
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: 4}, download.Completion{AudioRef: "ref-1"}, noStep())

	if !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("err = %v, want ErrLeaseLost: a claim that differs either way is not the owner", err)
	}
	if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionPending || got.AudioRef() != nil {
		t.Errorf("status = %v, audio_ref = %v, want the track pending with no audio", got.DownloadStatus(), got.AudioRef())
	}
}

func TestTrackLedger_AStaleReplaceKeepsTheTrackOnItsServingAudio(t *testing.T) {
	track, userId := newTrack(t, 1)
	if err := track.MarkReady("old-ref", ids.Real); err != nil {
		t.Fatal(err)
	}
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = 3 })
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: 2}, download.Completion{AudioRef: "new-ref", ReplaceAudio: true}, noStep())

	if !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("err = %v, want ErrLeaseLost", err)
	}
	got := storedTrack(t, store, track.ID())
	if got.DownloadStatus() != music.AcquisitionReady || got.AudioRef() == nil || *got.AudioRef() != "old-ref" {
		t.Errorf("status = %v, audio_ref = %v, want ready on old-ref", got.DownloadStatus(), got.AudioRef())
	}
	if len(store.updates) != 0 {
		t.Errorf("updates = %v, want none", store.updates)
	}
}

func TestTrackLedger_CompleteWithoutAClaimOnEitherSideGoesThrough(t *testing.T) {
	cases := []struct {
		name    string
		held    download.ClaimNumber
		current int
	}{
		{"no claim is declared", download.NoClaim, 3},
		{"the track tracks no lease", 3, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name+": complete", func(t *testing.T) {
			track, userId := newTrack(t, 1)
			librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = tc.current })
			store := newFakeStore(track)

			if err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: tc.held}, download.Completion{AudioRef: "ref-1"}, noStep()); err != nil {
				t.Fatal(err)
			}
			got := storedTrack(t, store, track.ID())
			if got.DownloadStatus() != music.AcquisitionReady || got.AudioRef() == nil || *got.AudioRef() != "ref-1" {
				t.Errorf("status = %v, audio_ref = %v, want ready on ref-1", got.DownloadStatus(), got.AudioRef())
			}
		})
	}
}

func TestTrackLedger_AClaimBetweenReadAndUpdateStopsTheOldOwnerFailingTheTrack(t *testing.T) {
	track, userId := newTrack(t, 1)
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = 2 })
	store := &reclaimingStore{fakeStore: newFakeStore(track)}

	err := newLibraryTracks(store).Fail(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: 2}, "boom")

	if !errors.Is(err, download.ErrLeaseLost) {
		t.Fatalf("err = %v, want ErrLeaseLost", err)
	}
	got := storedTrack(t, store.fakeStore, track.ID())
	if got.DownloadStatus() != music.AcquisitionPending || got.FailureReason() != nil {
		t.Errorf("status = %v, reason = %v, want pending with no failure", got.DownloadStatus(), got.FailureReason())
	}
	if got.AcquisitionFence() != 3 {
		t.Errorf("claim = %d, want the new owner's 3", got.AcquisitionFence())
	}
}

func TestTrackLedger_RevertAtIgnoresTheLease(t *testing.T) {
	track, userId := newTrack(t, 5)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AcquisitionFence = 3 })
	store := newFakeStore(track)

	if err := newLibraryTracks(store).RevertAt(t.Context(), download.TrackSnapshot{ID: track.ID(), UserId: userId, Version: 5}); err != nil {
		t.Fatal(err)
	}
	if got := storedTrack(t, store, track.ID()); got.DownloadStatus() != music.AcquisitionPending {
		t.Errorf("status = %v, want pending", got.DownloadStatus())
	}
}

func TestTrackLedger_RevertAtStartsTheAcquisitionAtTheInjectedClock(t *testing.T) {
	track, userId := newTrack(t, 5)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)
	pinned := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

	err := downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: store, Now: func() time.Time { return pinned }, IDs: ids.Real, Outbox: discardEvents()}).RevertAt(t.Context(), download.TrackSnapshot{ID: track.ID(), UserId: userId, Version: 5})
	if err != nil {
		t.Fatal(err)
	}
	got := storedTrack(t, store, track.ID())
	if got.AcquisitionStartedAt() == nil || !got.AcquisitionStartedAt().Equal(pinned) {
		t.Errorf("AcquisitionStartedAt = %v, want the injected %v", got.AcquisitionStartedAt(), pinned)
	}
}

func TestNewLibraryTracks_RefusesANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "construction without a clock succeeded, want a panic at construction", func() {
		downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: newFakeStore(), Now: nil, IDs: ids.Real, Outbox: discardEvents()})
	})
}

func TestNewLibraryTracks_RefusesANilIDSource(t *testing.T) {
	timingtest.ExpectPanic(t, "construction without an id source succeeded, want a panic at construction", func() {
		downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: newFakeStore(), Now: clock.Now, IDs: nil, Outbox: discardEvents()})
	})
}

func goldenRelabel() *download.TrackLabel {
	return &download.TrackLabel{
		MBID:     "25d68187-ee71-4f06-9e58-0b49d66bf8a8",
		Title:    "It’s Only Love (classic version)",
		Album:    "It’s Only Love",
		Year:     2025,
		ISRC:     "IETLH2500023",
		Duration: music.KnownTrackLength(194),
	}
}

func studioLabelledTrack(t *testing.T) (*librarydoor.Track, ids.UserId) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle("It's Only Love"), librarytest.WithArtist("Bryan Adams"), librarytest.WithAlbum("Reckless"))
	mbid, isrc, year, length := librarydoor.MBID("7933a65c-2c66-4ec1-9880-e46b5d2f05de"), "USAM18490008", 1984, trackLength(t, 195)
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) {
		s.CatalogMBID, s.ISRC, s.Year, s.CatalogDuration = &mbid, &isrc, &year, length
		s.Version = 1
	})
	return track, userId
}

func TestTrackLedger_CompleteWithARelabelStoresTheRecordingActuallyStored(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 194), ISRC: "IETLH2500023", Relabel: goldenRelabel()}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	got := storedTrack(t, store, track.ID())
	if got.Title() != "It’s Only Love (classic version)" || got.Album() != "It’s Only Love" {
		t.Errorf("title/album = %q / %q", got.Title(), got.Album())
	}
	if got.Year() == nil || *got.Year() != 2025 {
		t.Errorf("Year = %v, want 2025", got.Year())
	}
	if got.ISRC() == nil || *got.ISRC() != "IETLH2500023" {
		t.Errorf("ISRC = %v, want IETLH2500023", got.ISRC())
	}
	if got.CatalogMBID() == nil || *got.CatalogMBID() != "25d68187-ee71-4f06-9e58-0b49d66bf8a8" {
		t.Errorf("CatalogMBID = %v", got.CatalogMBID())
	}
	if got.CatalogDuration().Seconds() != 194 {
		t.Errorf("CatalogDuration = %v, want 194", got.CatalogDuration().Seconds())
	}
	if got.AudioLengthMismatch() {
		t.Error("AudioLengthMismatch = true, want the length checked against the new catalog length")
	}
	if !got.Relabelled() {
		t.Error("the written track did not carry the relabel to the store")
	}
}

func TestTrackLedger_CompleteWithAnImplausibleRelabelYearStillRelabelsWithoutTheYear(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)
	label := goldenRelabel()
	label.Year = 9999

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 194), ISRC: "IETLH2500023", Relabel: label}, noStep())
	if err != nil {
		t.Fatalf("a bad year lost the download: %v", err)
	}

	got := storedTrack(t, store, track.ID())
	if !got.Relabelled() || got.Title() != "It’s Only Love (classic version)" {
		t.Errorf("relabel not applied: relabelled=%v title=%q", got.Relabelled(), got.Title())
	}
	if got.Year() != nil {
		t.Errorf("Year = %v, want the implausible year dropped", *got.Year())
	}
}

func TestTrackLedger_CompleteWithoutARelabelKeepsTheTracksLabels(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 195), ISRC: "IETLH2500023"}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	got := storedTrack(t, store, track.ID())
	if got.Title() != "It's Only Love" || got.Album() != "Reckless" || *got.Year() != 1984 || *got.ISRC() != "USAM18490008" ||
		*got.CatalogMBID() != "7933a65c-2c66-4ec1-9880-e46b5d2f05de" || got.CatalogDuration().Seconds() != 195 {
		t.Errorf("labels changed without a relabel: %+v", got)
	}
	if got.Relabelled() {
		t.Error("Relabelled() = true without a relabel")
	}
}

func TestTrackLedger_ARefusedRelabelFailsTheCompletionAndWritesNothing(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)
	label := goldenRelabel()
	label.MBID = ""

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 194), Relabel: label}, noStep())

	if err == nil {
		t.Fatal("expected the completion to fail")
	}
	if len(store.updates) != 0 {
		t.Errorf("updates = %v, want none", store.updates)
	}
}

func TestTrackLedger_ARelabelSurvivesAVersionConflictRetry(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)
	store.conflicts = 1

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 194), Relabel: goldenRelabel()}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	if len(store.updates) != 2 {
		t.Fatalf("want 2 update attempts, got %v", store.updates)
	}
	got := storedTrack(t, store, track.ID())
	if got.Title() != "It’s Only Love (classic version)" || got.Album() != "It’s Only Love" {
		t.Errorf("title/album = %q / %q, want the re-recording's labels after the retry", got.Title(), got.Album())
	}
	if got.CatalogMBID() == nil || *got.CatalogMBID() != "25d68187-ee71-4f06-9e58-0b49d66bf8a8" {
		t.Errorf("CatalogMBID = %v, want the re-recording after the retry", got.CatalogMBID())
	}
	if got.DownloadStatus() != music.AcquisitionReady || got.AudioRef() == nil || *got.AudioRef() != "ref" {
		t.Errorf("audio did not land with the relabel: status=%v ref=%v", got.DownloadStatus(), got.AudioRef())
	}
}

func TestTrackLedger_ARelabelChecksTheMeasuredLengthAgainstTheNewCatalogLength(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)
	label := goldenRelabel()
	label.Duration = music.KnownTrackLength(400)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 195), Relabel: label}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	if got := storedTrack(t, store, track.ID()); !got.AudioLengthMismatch() {
		t.Error("AudioLengthMismatch = false: 195 s of audio against a 400 s relabelled length must be flagged")
	}
}

func TestTrackLedger_ARelabelWithNoKnownLengthLeavesNothingToMismatch(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)
	label := goldenRelabel()
	label.Duration = music.TrackLength{}

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 60), Relabel: label}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	got := storedTrack(t, store, track.ID())
	if got.CatalogDuration().Known() {
		t.Errorf("CatalogDuration = %v, want cleared", got.CatalogDuration().Seconds())
	}
	if got.AudioLengthMismatch() {
		t.Error("AudioLengthMismatch = true against the studio length the relabel cleared")
	}
}

func TestTrackLedger_TheRelabelsISRCWinsOverTheCompletionsISRC(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 194), ISRC: "USAM18490008", Relabel: goldenRelabel()}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	if got := storedTrack(t, store, track.ID()); got.ISRC() == nil || *got.ISRC() != "IETLH2500023" {
		t.Errorf("ISRC = %v, want the relabel's IETLH2500023", got.ISRC())
	}
}

func TestTrackLedger_ARelabelWithNoISRCTakesTheCompletionsResolvedISRC(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	store := newFakeStore(track)
	label := goldenRelabel()
	label.ISRC = ""

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", Duration: trackLength(t, 194), ISRC: "IETLH2500023", Relabel: label}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	if got := storedTrack(t, store, track.ID()); got.ISRC() == nil || *got.ISRC() != "IETLH2500023" {
		t.Errorf("ISRC = %v, want the completion's IETLH2500023 adopted after the relabel cleared the studio one", got.ISRC())
	}
}

func TestTrackLedger_AReplaceOfAReadyTrackCanRelabelIt(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	if err := track.MarkReady("studio-ref", ids.Real); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "rerecording-ref", ReplaceAudio: true, Duration: trackLength(t, 194), Relabel: goldenRelabel()}, noStep())
	if err != nil {
		t.Fatal(err)
	}

	got := storedTrack(t, store, track.ID())
	if got.AudioRef() == nil || *got.AudioRef() != "rerecording-ref" {
		t.Errorf("AudioRef = %v, want rerecording-ref", got.AudioRef())
	}
	if got.Title() != "It’s Only Love (classic version)" || got.Year() == nil || *got.Year() != 2025 {
		t.Errorf("title/year = %q / %v, want the re-recording's", got.Title(), got.Year())
	}
}

func TestTrackLedger_AnIllegalReplaceWithARelabelWritesNoLabels(t *testing.T) {
	track, userId := studioLabelledTrack(t)
	if err := track.FailAcquisition("boom"); err != nil {
		t.Fatal(err)
	}
	store := newFakeStore(track)

	err := newLibraryTracks(store).Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: download.NoClaim}, download.Completion{AudioRef: "ref", ReplaceAudio: true, Duration: trackLength(t, 194), Relabel: goldenRelabel()}, noStep())
	if !errors.Is(err, music.ErrIllegalAcquisitionTransition) {
		t.Fatalf("want ErrIllegalTransition, got %v", err)
	}

	if got := storedTrack(t, store, track.ID()); got.Title() != "It's Only Love" || *got.CatalogMBID() != "7933a65c-2c66-4ec1-9880-e46b5d2f05de" {
		t.Errorf("labels changed on a refused completion: %q / %v", got.Title(), *got.CatalogMBID())
	}
}

func trackLength(t *testing.T, seconds float64) music.TrackLength {
	t.Helper()
	length, err := music.TrackLengthOf(seconds)
	if err != nil {
		t.Fatalf("TrackLengthOf(%v) = %v", seconds, err)
	}
	return length
}

func TestEvidenceAcceptedFollowsTheTracksRuleForConfidenceAndEvidence(t *testing.T) {
	cases := []struct {
		name       string
		confidence float64
		evidence   *download.AcquisitionEvidence
		want       bool
	}{
		{"valid evidence", 0.5, &download.AcquisitionEvidence{Grade: "A"}, true},
		{"confidence out of range", 1.5, &download.AcquisitionEvidence{Grade: "A"}, false},
		{"evidence that cannot be written", 0.5, &download.AcquisitionEvidence{FingerprintScore: math.NaN()}, false},
		{"no evidence", 0.5, nil, false},
	}
	ledger := newLibraryTracks(newFakeStore())
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ledger.EvidenceAccepted(download.Completion{Confidence: tc.confidence, Evidence: tc.evidence})

			if got != tc.want {
				t.Errorf("EvidenceAccepted = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNewLibraryTracksRefusesAMissingClock(t *testing.T) {
	timingtest.ExpectPanic(t, "NewLibraryTracks returned, want a refusal", func() {
		downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: newFakeStore(), Now: nil, IDs: ids.Real, Outbox: discardEvents()})
	})
}

func TestComplete_HandsItsPipelineEventsToTheTrackWriteAndFailDoesNot(t *testing.T) {
	track, userId := newTrack(t, 1)
	store := newFakeStore(track)
	stager := &spyStager{}
	ledger := downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: store, Now: clock.Now, IDs: ids.Real, Outbox: stager})
	events := []download.PipelineEvent{{UserID: userId, TrackID: track.ID(), Name: "grade_written", Subject: "ref-1"}}

	if err := ledger.Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: userId, Number: 1}, download.Completion{AudioRef: "ref-1", Events: events}, noStep()); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	if len(stager.staged) != 1 || len(stager.staged[0]) != 1 || stager.staged[0][0].Name != "grade_written" {
		t.Fatalf("staged = %v, want the completion's one event", stager.staged)
	}
	if store.alongside == nil {
		t.Fatal("the track write got no work to run in its transaction")
	}

	other, otherUser := newTrack(t, 1)
	if err := downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: newFakeStore(other), Now: clock.Now, IDs: ids.Real, Outbox: stager}).Fail(t.Context(), download.TrackClaim{TrackID: other.ID(), UserID: otherUser, Number: 1}, "boom"); err != nil {
		t.Fatalf("Fail: %v", err)
	}
	if len(stager.staged) != 1 {
		t.Errorf("a failed acquisition staged events: %v", stager.staged)
	}
}

func TestNewLibraryTracks_RefusesAMissingOutbox(t *testing.T) {
	timingtest.ExpectPanic(t, "construction without an outbox succeeded, want a panic at construction", func() {
		downloadfromlibrary.NewLibraryTracks(downloadfromlibrary.Deps{Store: newFakeStore(), Now: clock.Now, IDs: ids.Real, Outbox: nil})
	})
}

func TestCompleteByAnotherOwnerIsNotFound(t *testing.T) {
	track, _ := newTrack(t, 1)

	err := newLibraryTracks(newFakeStore(track)).
		Complete(t.Context(), download.TrackClaim{TrackID: track.ID(), UserID: ids.NewUserId(ids.Real()), Number: 1}, download.Completion{AudioRef: "ref-1"}, noStep())

	if !errors.Is(err, download.ErrTrackNotFound) {
		t.Fatalf("Complete = %v, want ErrTrackNotFound", err)
	}
}

type unreadableStore struct{ *fakeStore }

func (unreadableStore) GetByID(context.Context, librarydoor.TrackId, ids.UserId) (*librarydoor.Track, error) {
	return nil, errors.New("connection reset")
}

func TestTrackLedger_ARefusalIsWrittenUnderTheClaimWithoutReadingTheTrack(t *testing.T) {
	store := unreadableStore{newFakeStore()}
	ledger := newLibraryTracks(store)

	err := ledger.Refuse(t.Context(), download.TrackClaim{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), Number: 3})

	if err != nil || !slices.Equal(store.refusals, []int{3}) {
		t.Errorf("Refuse = %v with refusals %v, want nil and one refusal under claim 3", err, store.refusals)
	}
}

func TestTrackLedger_ARefusalANewerClaimSupersedesIsLeaseLost(t *testing.T) {
	store := newFakeStore()
	store.refuseErr = librarydoor.ErrTrackFenceSuperseded
	ledger := newLibraryTracks(store)

	err := ledger.Refuse(t.Context(), download.TrackClaim{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), Number: 3})

	if !errors.Is(err, download.ErrLeaseLost) {
		t.Errorf("Refuse = %v, want ErrLeaseLost", err)
	}
}
