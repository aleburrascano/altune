package persistence_test

import (
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresTrackRepo_CountForUser_CountsOwnedRowsAndStopsAtTheBound(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	otherId := ids.NewUserId(ids.Real())

	for range 3 {
		seedTrackForDB(ctx, t, pool, userId)
	}
	seedTrackForDB(ctx, t, pool, otherId)

	whole, err := repo.CountForUser(ctx, userId, 10)
	if err != nil {
		t.Fatalf("CountForUser(10): %v", err)
	}
	if whole != 3 {
		t.Errorf("CountForUser(10) = %d, want 3 (another owner's track must not count)", whole)
	}

	bounded, err := repo.CountForUser(ctx, userId, 2)
	if err != nil {
		t.Fatalf("CountForUser(2): %v", err)
	}
	if bounded != 2 {
		t.Errorf("CountForUser(2) = %d, want 2: the count must stop at the bound", bounded)
	}
}

func TestPostgresTrackRepo_AddAndGetByID(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)

	_, created, err := repo.Add(ctx, track)
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if !created {
		t.Fatal("Add() created = false, want true")
	}

	got, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got == nil {
		t.Fatal("GetByID() returned nil, want track")
	}

	if got.ID().UUID() != track.ID().UUID() {
		t.Errorf("ID = %v, want %v", got.ID().UUID(), track.ID().UUID())
	}
	if got.UserId().UUID() != userId.UUID() {
		t.Errorf("UserId = %v, want %v", got.UserId().UUID(), userId.UUID())
	}
	if got.Title() != track.Title() {
		t.Errorf("Title = %q, want %q", got.Title(), track.Title())
	}
	if got.Artist() != track.Artist() {
		t.Errorf("Artist = %q, want %q", got.Artist(), track.Artist())
	}
	if got.Album() != track.Album() {
		t.Errorf("Album = %q, want %q", got.Album(), track.Album())
	}
	if got.DownloadStatus() != core.AcquisitionPending {
		t.Errorf("AcquisitionStatus = %v, want pending", got.DownloadStatus())
	}
	if got.DedupKey() != track.DedupKey() {
		t.Errorf("DedupKey = %q, want %q", got.DedupKey(), track.DedupKey())
	}
}

func TestPostgresTrackRepo_Add_DedupConflict(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track1 := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track1.ID(), userId)

	_, created1, err := repo.Add(ctx, track1)
	if err != nil {
		t.Fatalf("first Add() error = %v", err)
	}
	if !created1 {
		t.Fatal("first Add() created = false, want true")
	}

	track2 := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle(track1.Title()), librarytest.WithArtist(track1.Artist()), librarytest.WithAlbum(track1.Album()))
	cleanupTrack(t.Context(), t, pool, track2.ID(), userId)

	_, created2, err := repo.Add(ctx, track2)
	if err != nil {
		t.Fatalf("second Add() error = %v", err)
	}

	if created2 {
		t.Error("second Add() created = true, want false (dedup conflict)")
	}
}

func TestPostgresTrackRepo_ListForUser(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	tracks := make([]*core.Track, 3)
	for i := 0; i < 3; i++ {
		tracks[i] = librarytest.Track(t, librarytest.WithUser(userId))
		librarytest.AmendTrack(tracks[i], func(s *librarytest.TrackSnapshot) { s.AddedAt = clock.Now().UTC().Add(time.Duration(i) * time.Second) })
		cleanupTrack(t.Context(), t, pool, tracks[i].ID(), userId)
		if _, _, err := repo.Add(ctx, tracks[i]); err != nil {
			t.Fatalf("Add track %d: %v", i, err)
		}
	}

	got, total, err := repo.ListForUser(ctx, userId, 2, 0)
	if err != nil {
		t.Fatalf("ListForUser() error = %v", err)
	}

	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}
	if len(got) != 2 {
		t.Errorf("len(tracks) = %d, want 2", len(got))
	}

	if len(got) >= 2 && got[0].AddedAt().Before(got[1].AddedAt()) {
		t.Error("tracks not in descending added_at order")
	}

	got2, total2, err := repo.ListForUser(ctx, userId, 10, 2)
	if err != nil {
		t.Fatalf("ListForUser(offset=2) error = %v", err)
	}
	if total2 != 3 {
		t.Errorf("total at offset=2 = %d, want 3", total2)
	}
	if len(got2) != 1 {
		t.Errorf("len(tracks) at offset=2 = %d, want 1", len(got2))
	}
}

func TestPostgresTrackRepo_Update(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)

	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	audioRef := "s3://bucket/test-" + ids.Real().String() + ".opus"
	if err := track.MarkReady(audioRef, ids.Real); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}
	if err := repo.Update(ctx, track, track.Version()); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil {
		t.Fatalf("GetByID after update: %v", err)
	}
	if got == nil {
		t.Fatal("GetByID after update returned nil")
	}
	if got.DownloadStatus() != core.AcquisitionReady {
		t.Errorf("AcquisitionStatus = %v, want ready", got.DownloadStatus())
	}
	if got.AudioRef() == nil || *got.AudioRef() != audioRef {
		t.Errorf("AudioRef = %v, want %q", got.AudioRef(), audioRef)
	}
}

func TestPostgresTrackRepo_UpdateDoesNotClobberConcurrentMetadataEdit(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	loaded, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil {
		t.Fatalf("GetByID (acquisition read) error = %v", err)
	}
	if loaded == nil {
		t.Fatal("GetByID (acquisition read) returned nil")
	}

	const editedTitle = "Concurrently Retitled"
	const editedAlbum = "Concurrently Re-albumed"
	if _, err := pool.Exec(ctx,
		`UPDATE tracks SET title=$3, album=$4 WHERE id=$1 AND user_id=$2`,
		track.ID().UUID(), userId.UUID(), editedTitle, editedAlbum,
	); err != nil {
		t.Fatalf("concurrent metadata edit failed: %v", err)
	}

	audioRef := "s3://bucket/test-" + ids.Real().String() + ".opus"
	if err := loaded.MarkReady(audioRef, ids.Real); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}
	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil || got == nil {
		t.Fatalf("GetByID after update: got=%v err=%v", got, err)
	}
	if got.Title() != editedTitle {
		t.Errorf("Title = %q, want %q: the acquisition write clobbered a concurrent metadata edit (lost update)", got.Title(), editedTitle)
	}
	if got.Album() != editedAlbum {
		t.Errorf("Album = %q, want %q: the acquisition write clobbered a concurrent metadata edit (lost update)", got.Album(), editedAlbum)
	}
	if got.DownloadStatus() != core.AcquisitionReady {
		t.Errorf("AcquisitionStatus = %v, want ready", got.DownloadStatus())
	}
	if got.AudioRef() == nil || *got.AudioRef() != audioRef {
		t.Errorf("AudioRef = %v, want %q", got.AudioRef(), audioRef)
	}
}

func requireLoadedTrack(ctx context.Context, t *testing.T, repo *persistence.PostgresTrackRepository, id core.TrackId, userId ids.UserId, who string) *core.Track {
	t.Helper()
	got, err := repo.GetByID(ctx, id, userId)
	if err != nil || got == nil {
		t.Fatalf("GetByID (%s) got=%v err=%v", who, got, err)
	}
	return got
}

func TestPostgresTrackRepo_Update_SameColumnCASMiss(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	trackId := seedTrackForDB(ctx, t, pool, userId)

	writerA := requireLoadedTrack(ctx, t, repo, trackId, userId, "writer A")
	writerB := requireLoadedTrack(ctx, t, repo, trackId, userId, "writer B")
	if writerA.Version() != writerB.Version() {
		t.Fatalf("writers read different versions: A=%d B=%d", writerA.Version(), writerB.Version())
	}

	refA := "s3://bucket/winner-" + ids.Real().String() + ".opus"
	requireNoError(t, "writer A MarkReady", writerA.MarkReady(refA, ids.Real))
	requireNoError(t, "writer A Update", repo.Update(ctx, writerA, writerA.Version()))
	if writerA.Version() == writerB.Version() {
		t.Errorf("winning Update did not advance the row version (still %d)", writerA.Version())
	}

	requireNoError(t, "writer B MarkFailed", writerB.MarkFailed("stale settle from a racing writer"))
	err := repo.Update(ctx, writerB, writerB.Version())
	if !errors.Is(err, core.ErrTrackVersionConflict) {
		t.Fatalf("writer B Update() error = %v, want catalog.ErrTrackVersionConflict", err)
	}

	got := requireLoadedTrack(ctx, t, repo, trackId, userId, "after race")
	if got.DownloadStatus() != core.AcquisitionReady {
		t.Errorf("AcquisitionStatus = %v, want ready: writer B's stale settle clobbered the winner", got.DownloadStatus())
	}
	if got.AudioRef() == nil || *got.AudioRef() != refA {
		t.Errorf("AudioRef = %v, want %q: writer B's stale settle clobbered the winner", got.AudioRef(), refA)
	}
}

func TestPostgresTrackRepo_Update_DeletedRowIsNotAConflict(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	loaded, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil || loaded == nil {
		t.Fatalf("GetByID got=%v err=%v", loaded, err)
	}

	if _, _, err := repo.Delete(ctx, track.ID(), userId); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if err := loaded.MarkReady("s3://bucket/gone-"+ids.Real().String()+".opus", ids.Real); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}
	err = repo.Update(ctx, loaded, loaded.Version())
	if err == nil {
		t.Fatal("Update() on a deleted row returned nil, want an error")
	}
	if errors.Is(err, core.ErrTrackVersionConflict) {
		t.Errorf("Update() on a deleted row = %v, want not-found (not a version conflict)", err)
	}
	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Update() on a deleted row = %v, want it to wrap ErrTrackNotFound", err)
	}
}

func TestPostgresTrackRepo_UpdateFenced_DeletedRowIsNotFound(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	loaded, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil || loaded == nil {
		t.Fatalf("GetByID got=%v err=%v", loaded, err)
	}
	if _, _, err := repo.Delete(ctx, track.ID(), userId); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if err := loaded.MarkReady("s3://bucket/gone-"+ids.Real().String()+".opus", ids.Real); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}

	err = repo.UpdateFenced(ctx, loaded, core.WriteGuard{Version: loaded.Version(), Fence: 1}, database.NoTxWork)

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("UpdateFenced() on a deleted row = %v, want it to wrap ErrTrackNotFound", err)
	}
}

func TestPostgresTrackRepo_Delete(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)

	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	deleted, _, err := repo.Delete(ctx, track.ID(), userId)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if !deleted {
		t.Error("Delete() deleted = false, want true")
	}

	got, err := repo.GetByID(ctx, track.ID(), userId)
	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Fatalf("GetByID after delete: err = %v, want ErrTrackNotFound", err)
	}
	if got != nil {
		t.Errorf("GetByID after delete returned non-nil track: %v", got.ID())
	}

	deleted2, _, err := repo.Delete(ctx, track.ID(), userId)
	if err != nil {
		t.Fatalf("second Delete() error = %v", err)
	}
	if deleted2 {
		t.Error("second Delete() deleted = true, want false (already gone)")
	}
}

func TestPostgresTrackRepo_Delete_CrossTenantIDOR(t *testing.T) {
	pool := dbtest.Pool(t)
	trackRepo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	userB := ids.NewUserId(ids.Real())
	userA := ids.NewUserId(ids.Real())

	trackB := librarytest.Track(t, librarytest.WithUser(userB))
	cleanupTrack(t.Context(), t, pool, trackB.ID(), userB)
	if _, _, err := trackRepo.Add(ctx, trackB); err != nil {
		t.Fatalf("Add track B: %v", err)
	}

	plB := newTestPlaylistForDB(t, userB)
	cleanupPlaylist(t.Context(), t, pool, plB.ID, userB)
	if err := playlistRepo.Create(ctx, plB); err != nil {
		t.Fatalf("Create playlist B: %v", err)
	}
	if err := playlistRepo.AddTrack(ctx, userB, plB.ID, trackB.ID()); err != nil {
		t.Fatalf("AddTrack B: %v", err)
	}

	deleted, _, err := trackRepo.Delete(ctx, trackB.ID(), userA)
	if err != nil {
		t.Fatalf("Delete(trackB, userA) error = %v", err)
	}
	if deleted {
		t.Error("Delete(trackB, userA) deleted = true, want false (not owner)")
	}

	got, err := trackRepo.GetByID(ctx, trackB.ID(), userB)
	if err != nil {
		t.Fatalf("GetByID after cross-tenant delete: %v", err)
	}
	if got == nil {
		t.Fatal("B's track vanished after A's delete attempt")
	}

	_, gotTracks, err := playlistRepo.GetWithTracks(ctx, plB.ID, userB)
	if err != nil {
		t.Fatalf("GetWithTracks after cross-tenant delete: %v", err)
	}
	if len(gotTracks) != 1 {
		t.Fatalf("B's playlist has %d tracks after A's delete, want 1", len(gotTracks))
	}
	if gotTracks[0].ID().UUID() != trackB.ID().UUID() {
		t.Errorf("B's playlist track = %v, want %v", gotTracks[0].ID().UUID(), trackB.ID().UUID())
	}
}

func rawPlaylistPositions(t *testing.T, pool *pgxpool.Pool, playlistId core.PlaylistId) map[uuid.UUID]int {
	t.Helper()
	rows, err := pool.Query(t.Context(),
		`SELECT track_id, position FROM playlist_tracks WHERE playlist_id = $1`,
		playlistId.UUID())
	if err != nil {
		t.Fatalf("rawPlaylistPositions query: %v", err)
	}
	defer rows.Close()

	positions := map[uuid.UUID]int{}
	for rows.Next() {
		var (
			trackId uuid.UUID
			pos     int
		)
		if err := rows.Scan(&trackId, &pos); err != nil {
			t.Fatalf("rawPlaylistPositions scan: %v", err)
		}
		positions[trackId] = pos
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rawPlaylistPositions rows: %v", err)
	}
	return positions
}

func TestPostgresTrackRepo_Delete_EvictsFromAllPlaylists(t *testing.T) {
	pool := dbtest.Pool(t)
	trackRepo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	tracks := seedTracksForDB(ctx, t, pool, userId, 3)
	trackA, trackB, trackC := tracks[0], tracks[1], tracks[2]
	p1 := seedPlaylistHolding(ctx, t, pool, playlistRepo, userId, trackA, trackB, trackC)
	p2 := seedPlaylistHolding(ctx, t, pool, playlistRepo, userId, trackB, trackC)

	deleted, _, err := trackRepo.Delete(ctx, trackB, userId)
	if err != nil {
		t.Fatalf("Delete(trackB) error = %v", err)
	}
	if !deleted {
		t.Fatal("Delete(trackB) deleted = false, want true")
	}

	wantP1 := map[uuid.UUID]int{trackA.UUID(): 0, trackC.UUID(): 2}
	if got := rawPlaylistPositions(t, pool, p1.ID); !maps.Equal(got, wantP1) {
		t.Errorf("p1 positions = %v, want %v (trackB evicted, the rest keep their slots)", got, wantP1)
	}
	wantP2 := map[uuid.UUID]int{trackC.UUID(): 1}
	if got := rawPlaylistPositions(t, pool, p2.ID); !maps.Equal(got, wantP2) {
		t.Errorf("p2 positions = %v, want %v (trackB evicted)", got, wantP2)
	}
}

func seedPlaylistHolding(ctx context.Context, t *testing.T, pool *pgxpool.Pool, repo *persistence.PostgresPlaylistRepository, userId ids.UserId, trackIds ...core.TrackId) *core.Playlist {
	t.Helper()
	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(ctx, t, pool, pl.ID, userId)
	if err := repo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}
	for _, id := range trackIds {
		if err := repo.AddTrack(ctx, userId, pl.ID, id); err != nil {
			t.Fatalf("AddTrack: %v", err)
		}
	}
	return pl
}

func TestPostgresTrackRepo_GetByID_NotFound(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	got, err := repo.GetByID(ctx, librarytest.NewTrackId(), userId)
	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrTrackNotFound", err)
	}
	if got != nil {
		t.Errorf("GetByID() for missing track returned non-nil: %v", got.ID())
	}
}

func TestPostgresTrackRepo_GetByDedupAndIdempotencyKey_UnknownKeyIsNotFound(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	if got, err := repo.GetByDedupKey(ctx, userId, "no-such-dedup-key"); !errors.Is(err, core.ErrTrackNotFound) || got != nil {
		t.Errorf("GetByDedupKey = (%v, %v), want nil and ErrTrackNotFound", got, err)
	}
	if got, err := repo.GetByIdempotencyKey(ctx, userId, "no-such-idempotency-key"); !errors.Is(err, core.ErrTrackNotFound) || got != nil {
		t.Errorf("GetByIdempotencyKey = (%v, %v), want nil and ErrTrackNotFound", got, err)
	}
}

func TestPostgresTrackRepo_ListForUser_TotalPastTheEnd(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE user_id = $1`, userId.UUID())
	})
	for i := 0; i < 3; i++ {
		tr := librarytest.Track(t, librarytest.WithUser(userId))
		if _, _, err := repo.Add(ctx, tr); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}

	got, total, err := repo.ListForUser(ctx, userId, 2, 10)
	if err != nil {
		t.Fatalf("ListForUser: %v", err)
	}
	if len(got) != 0 || total != 3 {
		t.Fatalf("len=%d total=%d, want len=0 total=3", len(got), total)
	}
}

func keyed(t *testing.T, userId ids.UserId, key string) *core.Track {
	t.Helper()
	track := librarytest.Track(t, librarytest.WithUser(userId))
	librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.IdempotencyKey = &key })
	return track
}

func TestPostgresTrackRepo_ConcurrentAddSameKey(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	key := "idem-" + ids.Real().String()

	const concurrent = 8
	tracks := make([]*core.Track, concurrent)
	for i := range tracks {
		tr := keyed(t, userId, key)
		cleanupTrack(t.Context(), t, pool, tr.ID(), userId)
		tracks[i] = tr
	}

	start := make(chan struct{})
	stored := make([]*core.Track, concurrent)
	createdFlags := make([]bool, concurrent)
	errs := make([]error, concurrent)
	wg := timingtest.NewGroup(t)
	for i, tr := range tracks {
		wg.Go(t.Context(), func() {
			<-start
			stored[i], createdFlags[i], errs[i] = repo.Add(ctx, tr)
		})
	}
	close(start)
	wg.Wait()

	createdCount := 0
	var winnerID core.TrackId
	for i := range tracks {
		if errs[i] != nil {
			t.Fatalf("concurrent Add %d: %v", i, errs[i])
		}
		if stored[i] == nil {
			t.Fatalf("Add %d returned nil track", i)
		}
		if createdFlags[i] {
			createdCount++
			winnerID = stored[i].ID()
		}
	}
	if createdCount != 1 {
		t.Fatalf("created count = %d, want exactly 1 (the key must collapse concurrent creates)", createdCount)
	}
	for i := range stored {
		if stored[i].ID() != winnerID {
			t.Fatalf("Add %d returned id %s, want the single winning row %s", i, stored[i].ID(), winnerID)
		}
	}

	if got := countTracksForUser(ctx, t, pool, userId); got != 1 {
		t.Fatalf("row count for user = %d, want 1", got)
	}
}

func TestPostgresTrackRepo_ConcurrentAddsNeverPassTheLibraryCap(t *testing.T) {
	const libraryCap, concurrent = 3, 12
	pool := dbtest.Pool(t)
	repo := persistence.NewCappedPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics(), libraryCap)
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	tracks := make([]*core.Track, concurrent)
	for i := range tracks {
		tracks[i] = librarytest.Track(t, librarytest.WithUser(userId))
		cleanupTrack(t.Context(), t, pool, tracks[i].ID(), userId)
	}

	start := make(chan struct{})
	errs := make([]error, concurrent)
	created := make([]bool, concurrent)
	wg := timingtest.NewGroup(t)
	for i, tr := range tracks {
		wg.Go(t.Context(), func() {
			<-start
			_, created[i], errs[i] = repo.Add(ctx, tr)
		})
	}
	close(start)
	wg.Wait()

	createdCount, fullCount := 0, 0
	for i := range tracks {
		switch {
		case errs[i] == nil && created[i]:
			createdCount++
		case errors.Is(errs[i], core.ErrLibraryFull):
			fullCount++
		default:
			t.Fatalf("Add %d: created=%v err=%v, want created or ErrLibraryFull", i, created[i], errs[i])
		}
	}
	if createdCount != libraryCap || fullCount != concurrent-libraryCap {
		t.Fatalf("created %d and refused %d, want %d created and %d refused", createdCount, fullCount, libraryCap, concurrent-libraryCap)
	}
	if got := countTracksForUser(ctx, t, pool, userId); got != libraryCap {
		t.Fatalf("row count for user = %d, want %d", got, libraryCap)
	}
}

func TestPostgresTrackRepo_AddSameKeyAfterCommit(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	key := "idem-" + ids.Real().String()

	first := keyed(t, userId, key)
	cleanupTrack(t.Context(), t, pool, first.ID(), userId)
	firstStored, created, err := repo.Add(ctx, first)
	if err != nil {
		t.Fatalf("first Add: %v", err)
	}
	if !created {
		t.Fatalf("first Add created = false, want true")
	}

	retry := keyed(t, userId, key)
	cleanupTrack(t.Context(), t, pool, retry.ID(), userId)
	retryStored, created, err := repo.Add(ctx, retry)
	if err != nil {
		t.Fatalf("retry Add: %v", err)
	}
	if created {
		t.Fatalf("retry Add created = true, want false (the committed row must be returned)")
	}
	if retryStored == nil || retryStored.ID() != firstStored.ID() {
		t.Fatalf("retry returned %v, want the first stored row %s", retryStored, firstStored.ID())
	}

	if got := countTracksForUser(ctx, t, pool, userId); got != 1 {
		t.Fatalf("row count for user = %d, want 1", got)
	}
}

func TestPostgresTrackRepo_Update_RoundTripsAcquisitionConfidenceAndEvidence(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	before, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil || before == nil {
		t.Fatalf("GetByID before: %v %v", before, err)
	}
	if before.ConfidenceScore() != nil || before.EvidenceJSON() != nil {
		t.Fatalf("fresh track carries confidence %v evidence %s", before.ConfidenceScore(), before.EvidenceJSON())
	}

	evidence := `{"verdict": "hard", "acoustid_score": 0.9, "source_title": "Song"}`
	if err := track.SetAcquisitionConfidence(0.5, json.RawMessage(evidence)); err != nil {
		t.Fatalf("SetAcquisitionConfidence: %v", err)
	}
	if err := repo.Update(ctx, track, track.Version()); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil || got == nil {
		t.Fatalf("GetByID after: %v %v", got, err)
	}
	if got.AcquisitionConfidence() != 0.5 {
		t.Errorf("confidence = %v, want 0.5", got.AcquisitionConfidence())
	}
	var stored map[string]any
	if err := json.Unmarshal(got.AcquisitionEvidence(), &stored); err != nil {
		t.Fatalf("evidence not JSON: %v (%q)", err, got.AcquisitionEvidence())
	}
	if stored["verdict"] != "hard" || stored["source_title"] != "Song" {
		t.Errorf("evidence = %v", stored)
	}
}

func countTracksForUser(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId ids.UserId) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM tracks WHERE user_id = $1`, userId.UUID()).Scan(&n); err != nil {
		t.Fatalf("count tracks: %v", err)
	}
	return n
}

func TestPostgresTrackRepo_Add_LeavesTheJobRowToDownloadsEnqueue(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add: %v", err)
	}

	var jobRows int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM download_jobs WHERE track_id = $1`, track.ID().UUID()).Scan(&jobRows); err != nil {
		t.Fatalf("count job rows: %v", err)
	}
	if jobRows != 0 {
		t.Fatalf("job rows after Add = %d, want 0: library writes no queue state, download's Schedule creates the row and its requeue job recovers a lost one", jobRows)
	}
}

func seedTrackWithAudio(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId ids.UserId, status, audioRef string) core.TrackId {
	t.Helper()
	id := seedTrackForDB(ctx, t, pool, userId)
	var ref any
	if audioRef != "" {
		ref = audioRef
	}
	if _, err := pool.Exec(ctx,
		`UPDATE tracks SET acquisition_status = $1, audio_ref = $2 WHERE id = $3`,
		status, ref, id.UUID(),
	); err != nil {
		t.Fatalf("seedTrackWithAudio: %v", err)
	}
	return id
}

func setAudioRef(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id core.TrackId, audioRef string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `UPDATE tracks SET audio_ref = $1 WHERE id = $2`, audioRef, id.UUID()); err != nil {
		t.Fatalf("setAudioRef: %v", err)
	}
}

func TestPostgresTrackRepo_ListReadyAudioTracks_ReturnsOnlyReadyTracksWithAudio(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	var readyBefore int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM tracks WHERE acquisition_status = 'ready' AND audio_ref IS NOT NULL`,
	).Scan(&readyBefore); err != nil {
		t.Fatalf("count ready tracks: %v", err)
	}
	empty, err := repo.ListReadyAudioTracks(ctx)
	if err != nil {
		t.Fatalf("ListReadyAudioTracks() error = %v", err)
	}
	if empty == nil {
		t.Fatal("ListReadyAudioTracks() = nil, want a non-nil slice")
	}
	if readyBefore == 0 && len(empty) != 0 {
		t.Fatalf("len = %d with no matching rows, want 0", len(empty))
	}

	readyId := seedTrackWithAudio(ctx, t, pool, userId, "ready", ids.Real().String()+"/a.mp3")
	pendingId := seedTrackWithAudio(ctx, t, pool, userId, "pending", ids.Real().String()+"/b.mp3")
	noRefId := seedTrackWithAudio(ctx, t, pool, userId, "ready", "")

	got, err := repo.ListReadyAudioTracks(ctx)
	if err != nil {
		t.Fatalf("ListReadyAudioTracks() error = %v", err)
	}
	var found *ports.ReadyAudioTrack
	for i, track := range got {
		switch track.Id {
		case pendingId:
			t.Errorf("pending track %s was listed", pendingId)
		case noRefId:
			t.Errorf("ready track with NULL audio_ref %s was listed", noRefId)
		case readyId:
			found = &got[i]
		}
	}
	if found == nil {
		t.Fatalf("ready track %s missing from %d results", readyId, len(got))
	}
	if found.UserId != userId || found.Title == "" || found.Artist == "" || found.AudioRef == "" {
		t.Errorf("listed track = %+v, want owner %v and title, artist, audio_ref filled", *found, userId)
	}
}

func TestPostgresTrackRepo_AudioRefsUnderPrefix_MatchesLiteralPrefixOnly(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	u := ids.Real().String()

	staged := "staging/" + u + "/a.mp3"
	lookalikes := []string{"stagingX/" + u + "/a.mp3", "prod/staging/" + u + "/a.mp3", u + "/a.mp3"}
	seedTrackWithAudio(ctx, t, pool, userId, "ready", staged)
	for _, ref := range lookalikes {
		seedTrackWithAudio(ctx, t, pool, userId, "ready", ref)
	}

	got, err := repo.AudioRefsUnderPrefix(ctx, "staging/")
	if err != nil {
		t.Fatalf("AudioRefsUnderPrefix() error = %v", err)
	}
	if !got[staged] {
		t.Errorf("%q missing from result", staged)
	}
	for _, ref := range lookalikes {
		if got[ref] {
			t.Errorf("look-alike %q matched prefix staging/", ref)
		}
	}

	wild, err := repo.AudioRefsUnderPrefix(ctx, "st_ging/")
	if err != nil {
		t.Fatalf("AudioRefsUnderPrefix(st_ging/) error = %v", err)
	}
	if wild[staged] {
		t.Errorf("%q matched st_ging/: _ must not act as a wildcard", staged)
	}
}

func TestPostgresTrackRepo_AudioRefsUnderPrefix_DropsRefsThatChangeAway(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	u := ids.Real().String()

	staged := "staging/" + u + "/x.mp3"
	id := seedTrackWithAudio(ctx, t, pool, userId, "ready", staged)

	before, err := repo.AudioRefsUnderPrefix(ctx, "staging/")
	if err != nil {
		t.Fatalf("AudioRefsUnderPrefix() error = %v", err)
	}
	if !before[staged] {
		t.Fatalf("%q missing before the update", staged)
	}

	setAudioRef(ctx, t, pool, id, u+"/x.mp3")

	after, err := repo.AudioRefsUnderPrefix(ctx, "staging/")
	if err != nil {
		t.Fatalf("AudioRefsUnderPrefix() error = %v", err)
	}
	if after[staged] {
		t.Errorf("%q still listed after audio_ref moved out of staging/", staged)
	}
}

func TestPostgresTrackRepo_UpdateKeepsISRCCatalogLengthAndLengthFlag(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	track := librarytest.Track(t, librarytest.WithUser(userId))
	track.SetCatalogDuration(music.KnownTrackLength(235))
	stored, _, err := repo.Add(ctx, track)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	cleanupTrack(t.Context(), t, pool, stored.ID(), userId)

	if err := stored.MarkReady("ref", ids.Real); err != nil {
		t.Fatal(err)
	}
	audioLength := music.KnownTrackLength(137)
	stored.SetDuration(audioLength)
	stored.AdoptISRC("GBAYE0601498")
	if !stored.RecordAudioLength(audioLength) {
		t.Fatal("RecordAudioLength = false, want the 137 s file checked against the 235 s catalog length")
	}
	if err := repo.Update(ctx, stored, stored.Version()); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := repo.GetByID(ctx, stored.ID(), userId)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.CatalogDuration().Seconds() != 235 {
		t.Errorf("catalog length = %v, want 235", got.CatalogDuration().Seconds())
	}
	if got.Duration().Seconds() != 137 {
		t.Errorf("file length = %v, want 137", got.Duration().Seconds())
	}
	if got.ISRC() == nil || *got.ISRC() != "GBAYE0601498" {
		t.Errorf("ISRC = %v, want GBAYE0601498", got.ISRC())
	}
	if !got.AudioLengthMismatch() {
		t.Error("AudioLengthMismatch = false, want true")
	}
}

func TestPostgresTrackRepo_RoundTripsTheCatalogIdentity(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	pinned := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, pinned.ID(), userId)
	mbid := core.MBID("5b11f4ce-a62d-471e-81fc-a69a8278c7da")
	explicit := true
	sources := []core.CatalogSource{{Provider: "deezer", ExternalID: "42"}, {Provider: "soundcloud", ExternalID: "abc", URL: "https://soundcloud.com/artist/track"}}
	if err := pinned.SetCatalogIdentity(&mbid, &explicit, sources); err != nil {
		t.Fatal(err)
	}
	bare := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, bare.ID(), userId)

	for _, track := range []*core.Track{pinned, bare} {
		if _, created, err := repo.Add(ctx, track); err != nil || !created {
			t.Fatalf("Add() created=%v err=%v", created, err)
		}
	}

	got := requireLoadedTrack(ctx, t, repo, pinned.ID(), userId, "pinned")
	if got.CatalogMBID() == nil || *got.CatalogMBID() != mbid {
		t.Errorf("CatalogMBID = %v, want %q", got.CatalogMBID(), mbid)
	}
	if got.CatalogExplicit() == nil || !*got.CatalogExplicit() {
		t.Errorf("CatalogExplicit = %v, want true", got.CatalogExplicit())
	}
	if len(got.CatalogSources()) != 2 || got.CatalogSources()[0] != sources[0] || got.CatalogSources()[1] != sources[1] {
		t.Errorf("CatalogSources = %+v, want %+v", got.CatalogSources(), sources)
	}

	unpinned := requireLoadedTrack(ctx, t, repo, bare.ID(), userId, "bare")
	if unpinned.CatalogMBID() != nil || unpinned.CatalogExplicit() != nil || len(unpinned.CatalogSources()) != 0 {
		t.Errorf("a track added without identity must read back empty, got %+v %+v %+v",
			unpinned.CatalogMBID(), unpinned.CatalogExplicit(), unpinned.CatalogSources())
	}
}

func TestPostgresTrackRepo_GetByIDCarriesTheAcquisitionLeaseGeneration(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO download_jobs (track_id, attempts) VALUES ($1, 3)
		 ON CONFLICT (track_id) DO UPDATE SET attempts = EXCLUDED.attempts`, track.ID().UUID()); err != nil {
		t.Fatalf("simulate queue claims: %v", err)
	}

	loaded, err := repo.GetByID(ctx, track.ID(), userId)
	if err != nil || loaded == nil {
		t.Fatalf("GetByID = %v, %v", loaded, err)
	}
	if loaded.AcquisitionFence() != 3 {
		t.Fatalf("AcquisitionFence = %d, want 3", loaded.AcquisitionFence())
	}

	librarytest.AmendTrack(loaded, func(s *librarytest.TrackSnapshot) {
		s.Title = "renamed " + ids.Real().String()
		s.AcquisitionFence = 99
	})
	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	var stored int
	if err := pool.QueryRow(ctx,
		`SELECT attempts FROM download_jobs WHERE track_id = $1`, track.ID().UUID()).Scan(&stored); err != nil {
		t.Fatalf("read acquisition_attempts: %v", err)
	}
	if stored != 3 {
		t.Errorf("acquisition_attempts after Update = %d, want 3 (only the queue writes it)", stored)
	}
}

func TestPostgresTrackRepo_UpdateOfARelabelledTrackPersistsTheSixLabelColumns(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	loaded := requireLoadedTrack(ctx, t, repo, track.ID(), userId, "before update")

	const mbid = "25d68187-ee71-4f06-9e58-0b49d66bf8a8"
	requireNoError(t, "RelabelAsRecording", loaded.RelabelAsRecording(mbid, "It’s Only Love (classic version)", "It’s Only Love", 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now))
	requireNoError(t, "MarkReady", loaded.MarkReady("s3://bucket/test-"+ids.Real().String()+".opus", ids.Real))
	requireNoError(t, "Update", repo.Update(ctx, loaded, loaded.Version()))

	got := requireLoadedTrack(ctx, t, repo, track.ID(), userId, "after update")
	if got.Title() != "It’s Only Love (classic version)" || got.Album() != "It’s Only Love" {
		t.Errorf("title/album = %q / %q", got.Title(), got.Album())
	}
	if got.Year() == nil || *got.Year() != 2025 {
		t.Errorf("Year = %v, want 2025", got.Year())
	}
	if got.DedupKey() != loaded.DedupKey() {
		t.Errorf("DedupKey = %q, want %q", got.DedupKey(), loaded.DedupKey())
	}
	if got.CatalogMBID() == nil || *got.CatalogMBID() != mbid {
		t.Errorf("CatalogMBID = %v, want %s", got.CatalogMBID(), mbid)
	}
	if got.CatalogDuration().Seconds() != 194 {
		t.Errorf("CatalogDuration = %v, want 194", got.CatalogDuration().Seconds())
	}
	if got.ISRC() == nil || *got.ISRC() != "IETLH2500023" {
		t.Errorf("ISRC = %v, want IETLH2500023", got.ISRC())
	}
}

func addAndLoadForRelabel(ctx context.Context, t *testing.T, repo *persistence.PostgresTrackRepository, pool *pgxpool.Pool, track *core.Track) *core.Track {
	t.Helper()
	cleanupTrack(ctx, t, pool, track.ID(), track.UserId())
	if _, _, err := repo.Add(ctx, track); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	loaded, err := repo.GetByID(ctx, track.ID(), track.UserId())
	if err != nil || loaded == nil {
		t.Fatalf("GetByID: got=%v err=%v", loaded, err)
	}
	return loaded
}

func TestPostgresTrackRepo_ARelabelOntoAnotherOfTheUsersTracksFailsAndLandsNothing(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	existing := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle("It’s Only Love (classic version)"), librarytest.WithArtist("Bryan Adams"), librarytest.WithAlbum("It’s Only Love"))
	addAndLoadForRelabel(ctx, t, repo, pool, existing)
	studio := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle("It's Only Love"), librarytest.WithArtist("Bryan Adams"), librarytest.WithAlbum("Reckless"))
	loaded := addAndLoadForRelabel(ctx, t, repo, pool, studio)

	if err := loaded.RelabelAsRecording("25d68187-ee71-4f06-9e58-0b49d66bf8a8", "It’s Only Love (classic version)", "It’s Only Love", 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now); err != nil {
		t.Fatal(err)
	}
	if err := loaded.MarkReady("s3://bucket/test-"+ids.Real().String()+".opus", ids.Real); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, loaded, loaded.Version()); err == nil {
		t.Fatal("Update() = nil, want the dedup collision to fail the write")
	}

	got, err := repo.GetByID(ctx, studio.ID(), userId)
	if err != nil || got == nil {
		t.Fatalf("GetByID after failed update: got=%v err=%v", got, err)
	}
	if got.Title() != "It's Only Love" || got.Album() != "Reckless" {
		t.Errorf("title/album = %q / %q, want the studio labels kept", got.Title(), got.Album())
	}
	if got.DownloadStatus() == core.AcquisitionReady || got.AudioRef() != nil {
		t.Errorf("audio landed without its relabel: status=%v ref=%v", got.DownloadStatus(), got.AudioRef())
	}
}

func TestPostgresTrackRepo_AStaleRelabelWritesNoLabelColumns(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	studio := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle("It's Only Love "+ids.Real().String()[:8]), librarytest.WithArtist("Bryan Adams"), librarytest.WithAlbum("Reckless"))
	loaded := addAndLoadForRelabel(ctx, t, repo, pool, studio)

	if err := loaded.RelabelAsRecording("25d68187-ee71-4f06-9e58-0b49d66bf8a8", "It’s Only Love (classic version)", "It’s Only Love", 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now); err != nil {
		t.Fatal(err)
	}
	if err := loaded.MarkReady("s3://bucket/test-"+ids.Real().String()+".opus", ids.Real); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, loaded, loaded.Version()+1); !errors.Is(err, core.ErrTrackVersionConflict) {
		t.Fatalf("Update() at a stale version = %v, want ErrTrackVersionConflict", err)
	}

	got, err := repo.GetByID(ctx, studio.ID(), userId)
	if err != nil || got == nil {
		t.Fatalf("GetByID: got=%v err=%v", got, err)
	}
	if got.Title() != studio.Title() || got.Album() != "Reckless" || got.CatalogMBID() != nil || got.Year() != nil {
		t.Errorf("labels written by a refused CAS: title=%q album=%q mbid=%v year=%v", got.Title(), got.Album(), got.CatalogMBID(), got.Year())
	}
}

func TestPostgresTrackRepo_ARelabelThatClearsYearISRCAndLengthStoresNulls(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	studio := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle("It's Only Love "+ids.Real().String()[:8]), librarytest.WithArtist("Bryan Adams"), librarytest.WithAlbum("Reckless"))
	loaded := addAndLoadForRelabel(ctx, t, repo, pool, studio)
	if err := loaded.RelabelAsRecording("7933a65c-2c66-4ec1-9880-e46b5d2f05de", "Studio", "Reckless", 1984, "USAM18490008", music.KnownTrackLength(195), clock.Now); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("first Update() error = %v", err)
	}
	labelled, err := repo.GetByID(ctx, studio.ID(), userId)
	if err != nil || labelled == nil {
		t.Fatalf("GetByID: got=%v err=%v", labelled, err)
	}

	const title = "It’s Only Love (classic version)"
	if err := labelled.RelabelAsRecording("25d68187-ee71-4f06-9e58-0b49d66bf8a8", title, "", 0, "", music.TrackLength{}, clock.Now); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, labelled, labelled.Version()); err != nil {
		t.Fatalf("second Update() error = %v", err)
	}

	got, err := repo.GetByID(ctx, studio.ID(), userId)
	if err != nil || got == nil {
		t.Fatalf("GetByID: got=%v err=%v", got, err)
	}
	if got.Title() != title || got.Album() != title {
		t.Errorf("title/album = %q / %q, want %q for both", got.Title(), got.Album(), title)
	}
	if got.Year() != nil || got.ISRC() != nil || got.CatalogDuration().Known() {
		t.Errorf("year/isrc/length = %v/%v/%v, want all NULL after a relabel that knows none", got.Year(), got.ISRC(), got.CatalogDuration().Seconds())
	}
	var catalogIsNull bool
	if err := pool.QueryRow(ctx, `SELECT catalog_duration_seconds IS NULL FROM tracks WHERE id = $1`, studio.ID().UUID()).Scan(&catalogIsNull); err != nil || !catalogIsNull {
		t.Errorf("catalog_duration_seconds IS NULL = %v, err %v; want an unknown length stored as NULL", catalogIsNull, err)
	}
}

func TestPostgresTrackRepo_AReloadedRelabelledTrackDoesNotRewriteLabelsOnItsNextWrite(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	studio := librarytest.Track(t, librarytest.WithUser(userId), librarytest.WithTitle("It's Only Love "+ids.Real().String()[:8]), librarytest.WithArtist("Bryan Adams"), librarytest.WithAlbum("Reckless"))
	loaded := addAndLoadForRelabel(ctx, t, repo, pool, studio)
	if err := loaded.RelabelAsRecording("25d68187-ee71-4f06-9e58-0b49d66bf8a8", "It’s Only Love (classic version)", "It’s Only Love", 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now); err != nil {
		t.Fatal(err)
	}
	if err := loaded.MarkReady("s3://bucket/test-"+ids.Real().String()+".opus", ids.Real); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("relabel Update() error = %v", err)
	}

	reloaded, err := repo.GetByID(ctx, studio.ID(), userId)
	if err != nil || reloaded == nil {
		t.Fatalf("GetByID: got=%v err=%v", reloaded, err)
	}
	if reloaded.Relabelled() {
		t.Fatal("Relabelled() = true on a freshly loaded track")
	}
	const editedTitle = "Owner Retitled"
	if _, err := pool.Exec(ctx, `UPDATE tracks SET title=$3 WHERE id=$1 AND user_id=$2`,
		studio.ID().UUID(), userId.UUID(), editedTitle); err != nil {
		t.Fatalf("concurrent metadata edit failed: %v", err)
	}
	if err := reloaded.ReplaceAudio("s3://bucket/test-"+ids.Real().String()+".opus", ids.Real); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, reloaded, reloaded.Version()); err != nil {
		t.Fatalf("replace Update() error = %v", err)
	}

	got, err := repo.GetByID(ctx, studio.ID(), userId)
	if err != nil || got == nil {
		t.Fatalf("GetByID: got=%v err=%v", got, err)
	}
	if got.Title() != editedTitle {
		t.Errorf("Title = %q, want %q: a later non-relabel write clobbered a metadata edit", got.Title(), editedTitle)
	}
}

type queryTrace struct {
	mu        sync.Mutex
	queries   []string
	afterNext func()
}

func tracedPool(t *testing.T) (*pgxpool.Pool, *queryTrace) {
	t.Helper()
	trace := &queryTrace{}
	return dbtest.TracedPool(t, trace), trace
}

func (q *queryTrace) afterNextQuery(f func()) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.afterNext = f
}

func (q *queryTrace) ran(fragment string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	n := 0
	for _, sql := range q.queries {
		if strings.Contains(sql, fragment) {
			n++
		}
	}
	return n
}

func (q *queryTrace) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.queries = append(q.queries, data.SQL)
	return ctx
}

func (q *queryTrace) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {
	q.mu.Lock()
	f := q.afterNext
	q.afterNext = nil
	q.mu.Unlock()
	if f != nil {
		f()
	}
}

const trackListCeiling = 50_000

const libraryPageSize = 2000

const ownedRefsPageSQL = "FROM tracks WHERE user_id = $1 AND id > $2"

const readyAudioPageSQL = "WHERE acquisition_status = $3 AND audio_ref IS NOT NULL AND id > $1"

func TestPostgresTrackRepo_TrackListsStopAtTheirCeilingInLibraryPages(t *testing.T) {
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	seedBulkTracks(ctx, t, dbtest.Pool(t), userId, trackListCeiling+1)
	pool, trace := tracedPool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())

	t.Run("owned track refs", func(t *testing.T) {
		refs, err := repo.ListOwnedTrackRefs(ctx, userId)
		if err != nil {
			t.Fatalf("ListOwnedTrackRefs: %v", err)
		}
		distinct := map[core.TrackId]bool{}
		for _, ref := range refs {
			distinct[ref.ID] = true
		}
		assertCeilingInPages(t, len(refs), len(distinct), trace.ran(ownedRefsPageSQL))
	})

	t.Run("ready audio tracks", func(t *testing.T) {
		tracks, err := repo.ListReadyAudioTracks(ctx)
		if err != nil {
			t.Fatalf("ListReadyAudioTracks: %v", err)
		}
		distinct := map[core.TrackId]bool{}
		for _, track := range tracks {
			distinct[track.Id] = true
		}
		assertCeilingInPages(t, len(tracks), len(distinct), trace.ran(readyAudioPageSQL))
	})
}

func assertCeilingInPages(t *testing.T, got, distinct, pages int) {
	t.Helper()
	if got != trackListCeiling || distinct != trackListCeiling {
		t.Errorf("listed %d (%d distinct) of %d seeded, want exactly the %d ceiling", got, distinct, trackListCeiling+1, trackListCeiling)
	}
	if want := trackListCeiling / libraryPageSize; pages != want {
		t.Errorf("read %d pages, want %d pages of %d", pages, want, libraryPageSize)
	}
}

const countTracksSQL = "SELECT count(*) FROM tracks WHERE user_id = $1"

func deleteOneTrack(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId ids.UserId) {
	t.Helper()
	tag, err := pool.Exec(ctx, `DELETE FROM tracks WHERE id = (SELECT id FROM tracks WHERE user_id = $1 LIMIT 1)`, userId.UUID())
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("delete one track: %v (%d rows)", err, tag.RowsAffected())
	}
}

func TestPostgresTrackRepo_ListForUser_CountsOnlyWhenThePageCannotProveTheTotal(t *testing.T) {
	plain := dbtest.Pool(t)
	cases := []struct {
		name                  string
		seeded, limit, offset int
		betweenPageAndCount   func(context.Context, *testing.T, *pgxpool.Pool, ids.UserId)
		wantTotal             int
		wantCounted           bool
	}{
		{"short first page is the whole set", 7, 50, 0, nil, 7, false},
		{"short later page ends the set", 120, 50, 100, nil, 120, false},
		{"empty first page means zero", 0, 50, 0, nil, 0, false},
		{"full page needs a count", 180, 50, 0, nil, 180, true},
		{"empty page past the end needs a count", 180, 50, 500, nil, 180, true},
		{"a count that misses a row deleted after the page is clamped", 100, 50, 50, deleteOneTrack, 100, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			userId := ids.NewUserId(ids.Real())
			seedBulkTracks(t.Context(), t, plain, userId, tc.seeded)
			pool, trace := tracedPool(t)
			if tc.betweenPageAndCount != nil {
				trace.afterNextQuery(func() { tc.betweenPageAndCount(t.Context(), t, plain, userId) })
			}

			_, total, err := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()).ListForUser(t.Context(), userId, tc.limit, tc.offset)

			if err != nil || total != tc.wantTotal {
				t.Fatalf("ListForUser = total %d, err %v; want %d, nil", total, err, tc.wantTotal)
			}
			if counted := trace.ran(countTracksSQL) == 1; counted != tc.wantCounted {
				t.Errorf("count query ran = %v, want %v", counted, tc.wantCounted)
			}
		})
	}
}

func TestPostgresTrackRepo_ListForUser_ReturnsTheCountsFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	userId := ids.NewUserId(ids.Real())
	seedBulkTracks(ctx, t, dbtest.Pool(t), userId, 60)
	pool, trace := tracedPool(t)
	trace.afterNextQuery(cancel)

	_, _, err := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()).ListForUser(ctx, userId, 50, 500)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want the count's context.Canceled", err)
	}
}

func TestTrackAcquisitionView_PublishesOnlyItsColumnsLocksTracksAndRefusesWrites(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := t.Context()
	id := seedTrackForDB(ctx, t, pool, ids.NewUserId(ids.Real()))

	rows, err := pool.Query(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_name = 'library_track_acquisition' AND table_schema = current_schema() ORDER BY ordinal_position`)
	if err != nil {
		t.Fatalf("list the view's columns: %v", err)
	}
	columns, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("read the view's columns: %v", err)
	}
	want := []string{"id", "user_id", "acquisition_status", "acquisition_started_at", "has_audio", "has_source_url", "grade", "source_format_id", "source_kbps"}
	if strings.Join(columns, ",") != strings.Join(want, ",") {
		t.Errorf("view columns = %v, want %v", columns, want)
	}

	tx := dbtest.TxOn(ctx, t, pool)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM library_track_acquisition WHERE id = $1 FOR UPDATE`, id.UUID()); err != nil {
		t.Fatalf("lock through the view: %v", err)
	}
	locked, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	if _, err := pool.Exec(locked, `SELECT 1 FROM tracks WHERE id = $1 FOR UPDATE NOWAIT`, id.UUID()); err == nil {
		t.Error("the tracks row is free while the view holds it, want it locked")
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("rollback: %v", err)
	}

	for _, write := range []string{
		`UPDATE library_track_acquisition SET acquisition_status = 'failed' WHERE id = $1`,
		`DELETE FROM library_track_acquisition WHERE id = $1`,
	} {
		if _, err := pool.Exec(ctx, write, id.UUID()); err == nil {
			t.Errorf("%s = nil, want the read-only view to refuse it", write)
		}
	}
}

func seedClaimedTrack(t *testing.T, pool *pgxpool.Pool, repo *persistence.PostgresTrackRepository, claims int) *core.Track {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := repo.Add(t.Context(), track); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO download_jobs (track_id, attempts) VALUES ($1, $2)
		 ON CONFLICT (track_id) DO UPDATE SET attempts = EXCLUDED.attempts`, track.ID().UUID(), claims); err != nil {
		t.Fatalf("simulate queue claims: %v", err)
	}
	return track
}

func reread(t *testing.T, repo *persistence.PostgresTrackRepository, track *core.Track) *core.Track {
	t.Helper()
	got, err := repo.GetByID(t.Context(), track.ID(), track.UserId())
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	return got
}

func TestPostgresTrackRepo_RefuseAcquisitionFailsAPendingTrackItsClaimStillHolds(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	track := seedClaimedTrack(t, pool, repo, 3)
	before := reread(t, repo, track).Version()

	if err := repo.RefuseAcquisition(t.Context(), track.ID(), track.UserId(), 3); err != nil {
		t.Fatalf("RefuseAcquisition = %v, want nil", err)
	}

	got := reread(t, repo, track)
	if got.DownloadStatus() != core.AcquisitionFailed || got.FailureReason() == nil || *got.FailureReason() != string(core.FailureAcquisitionRefused) || got.Version() != before+1 {
		t.Errorf("track = %s (%v) at version %d, want failed as %q at version %d", got.DownloadStatus(), got.FailureReason(), got.Version(), core.FailureAcquisitionRefused, before+1)
	}
}

func TestPostgresTrackRepo_RefuseAcquisitionLeavesATrackANewerClaimHolds(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	track := seedClaimedTrack(t, pool, repo, 4)

	if err := repo.RefuseAcquisition(t.Context(), track.ID(), track.UserId(), 3); !errors.Is(err, core.ErrTrackFenceSuperseded) {
		t.Errorf("RefuseAcquisition = %v, want %v", err, core.ErrTrackFenceSuperseded)
	}
	if got := reread(t, repo, track); got.DownloadStatus() != core.AcquisitionPending {
		t.Errorf("track = %s, want it left pending for the newer claim", got.DownloadStatus())
	}
}

func TestPostgresTrackRepo_RefuseAcquisitionLeavesAReadyTrack(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	track := seedClaimedTrack(t, pool, repo, 3)
	if err := track.MarkReady("s3://bucket/test-"+ids.Real().String()+".opus", ids.Real); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}
	if err := repo.Update(t.Context(), track, track.Version()); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if err := repo.RefuseAcquisition(t.Context(), track.ID(), track.UserId(), 3); !errors.Is(err, core.ErrIllegalAcquisitionTransition) {
		t.Errorf("RefuseAcquisition = %v, want %v", err, core.ErrIllegalAcquisitionTransition)
	}
	if got := reread(t, repo, track); got.DownloadStatus() != core.AcquisitionReady {
		t.Errorf("track = %s, want it left ready", got.DownloadStatus())
	}
}

func awaitAWaitOnTheTracksRow(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks l JOIN pg_stat_activity a ON a.pid = l.pid
			WHERE NOT l.granted AND a.datname = current_database() AND a.query LIKE '%acquisition_status%'`).Scan(&waiting); err == nil && waiting > 0 {
			return
		}
	}
	t.Fatal("the refusal never waited on the track row the other transaction holds")
}

func TestPostgresTrackRepo_RefuseAcquisitionWaitsForAWriterThatLocksTheTrackThenItsJob(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	track := seedClaimedTrack(t, pool, repo, 3)
	ctx := t.Context()
	tx := dbtest.TxOn(ctx, t, pool)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM tracks WHERE id = $1 FOR NO KEY UPDATE`, track.ID().UUID()); err != nil {
		t.Fatalf("lock the track: %v", err)
	}

	var refused error
	wg := timingtest.NewGroup(t)
	wg.Go(ctx, func() { refused = repo.RefuseAcquisition(ctx, track.ID(), track.UserId(), 3) })
	awaitAWaitOnTheTracksRow(t, pool)
	_, wrote := tx.Exec(ctx, `UPDATE download_jobs SET lease_until = NULL WHERE track_id = $1`, track.ID().UUID())
	committed := tx.Commit(ctx)
	wg.Wait()

	if wrote != nil || committed != nil || refused != nil {
		t.Errorf("writer = %v, commit = %v, refusal = %v, want all nil: the refusal must lock the track before the job, as every writer does", wrote, committed, refused)
	}
}

func TestPostgresTrackRepo_RefuseAcquisitionOfAMissingTrackIsNotFound(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())

	err := repo.RefuseAcquisition(t.Context(), ids.NewTrackId(), ids.NewUserId(ids.Real()), 3)

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("RefuseAcquisition = %v, want %v", err, core.ErrTrackNotFound)
	}
}
