package persistence_test

import (
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/service"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	sharedids "altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresPlaylistRepo_CountForUser_CountsOwnedRowsAndStopsAtTheBound(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	otherId := sharedids.NewUserId(sharedids.Real())

	for range 3 {
		seedPlaylistForDB(ctx, t, pool, userId)
	}
	seedPlaylistForDB(ctx, t, pool, otherId)

	whole, err := repo.CountForUser(ctx, userId, 10)
	if err != nil {
		t.Fatalf("CountForUser(10): %v", err)
	}
	if whole != 3 {
		t.Errorf("CountForUser(10) = %d, want 3 (another owner's playlist must not count)", whole)
	}

	bounded, err := repo.CountForUser(ctx, userId, 2)
	if err != nil {
		t.Fatalf("CountForUser(2): %v", err)
	}
	if bounded != 2 {
		t.Errorf("CountForUser(2) = %d, want 2: the count must stop at the bound", bounded)
	}
}

func TestPostgresPlaylistRepo_CreateKeyed_ARepeatedKeyReturnsTheFirstRowAndRacesToOne(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	otherId := sharedids.NewUserId(sharedids.Real())

	first, created, err := repo.CreateKeyed(ctx, newTestPlaylistForDB(t, userId), "k1")
	if err != nil || !created {
		t.Fatalf("first CreateKeyed = (%v, %v), want created", created, err)
	}
	again, created, err := repo.CreateKeyed(ctx, newTestPlaylistForDB(t, userId), "k1")
	if err != nil || created || again.ID != first.ID {
		t.Fatalf("repeat CreateKeyed = (%v, %v, %v), want the first playlist", again, created, err)
	}
	theirs, created, err := repo.CreateKeyed(ctx, newTestPlaylistForDB(t, otherId), "k1")
	if err != nil || !created || theirs.ID == first.ID {
		t.Fatalf("other user's CreateKeyed = (%v, %v, %v), want their own playlist", theirs, created, err)
	}

	if winners := countRacingCreates(ctx, t, repo, userId, "race", 8); winners != 1 {
		t.Errorf("%d racing creates reported created, want exactly 1", winners)
	}
	if !keyFound(ctx, t, repo, userId, "race") {
		t.Fatal("GetByIdempotencyKey(race) = not found, want the winner")
	}
	if keyFound(ctx, t, repo, userId, "never") {
		t.Fatal("GetByIdempotencyKey(never) = found, want not found")
	}
}

func countRacingCreates(ctx context.Context, t *testing.T, repo *persistence.PostgresPlaylistRepository, userId sharedids.UserId, key string, racers int) int {
	t.Helper()
	wg := timingtest.NewGroup(t)
	var mu sync.Mutex
	winners := 0
	for range racers {
		wg.Go(ctx, func() {
			_, made, raceErr := repo.CreateKeyed(ctx, newTestPlaylistForDB(t, userId), key)
			if raceErr != nil {
				t.Errorf("racing CreateKeyed: %v", raceErr)
			}
			if !made {
				return
			}
			mu.Lock()
			winners++
			mu.Unlock()
		})
	}
	wg.Wait()
	return winners
}

func keyFound(ctx context.Context, t *testing.T, repo *persistence.PostgresPlaylistRepository, userId sharedids.UserId, key string) bool {
	t.Helper()
	_, found, err := repo.GetByIdempotencyKey(ctx, userId, key)
	if err != nil {
		t.Fatalf("GetByIdempotencyKey(%q): %v", key, err)
	}
	return found
}

func TestPostgresPlaylistRepo_CreateAndGetByID(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)

	if err := repo.Create(ctx, pl); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, _, err := repo.GetByID(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got == nil {
		t.Fatal("GetByID() returned nil, want playlist")
	}

	if got.ID.UUID() != pl.ID.UUID() {
		t.Errorf("ID = %v, want %v", got.ID.UUID(), pl.ID.UUID())
	}
	if got.UserId.UUID() != userId.UUID() {
		t.Errorf("UserId = %v, want %v", got.UserId.UUID(), userId.UUID())
	}
	if got.Name != pl.Name {
		t.Errorf("Name = %q, want %q", got.Name, pl.Name)
	}
	if got.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero")
	}
	if got.UpdatedAt.IsZero() {
		t.Error("UpdatedAt is zero")
	}
}

func TestPostgresPlaylistRepo_ListForUser(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	for i := 0; i < 3; i++ {
		pl := newTestPlaylistForDB(t, userId)
		pl.CreatedAt = clock.Now().UTC().Add(time.Duration(i) * time.Second)
		pl.UpdatedAt = pl.CreatedAt
		cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)
		if err := repo.Create(ctx, pl); err != nil {
			t.Fatalf("Create playlist %d: %v", i, err)
		}
	}

	got, err := repo.ListForUser(ctx, userId, domain.PlaylistSortRecent, "", 10, 0)
	if err != nil {
		t.Fatalf("ListForUser() error = %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("len(playlists) = %d, want 3", len(got))
	}

	for i := 1; i < len(got); i++ {
		if got[i-1].Playlist.CreatedAt.Before(got[i].Playlist.CreatedAt) {
			t.Errorf("playlists not in descending created_at order at index %d", i)
		}
	}
}

func TestPostgresPlaylistRepo_ListForUserPagesWithoutRepeatingARow(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	createdAt := clock.Now().UTC()
	for i := 0; i < 3; i++ {
		pl := newTestPlaylistForDB(t, userId)
		pl.CreatedAt = createdAt
		pl.UpdatedAt = createdAt
		cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)
		if err := repo.Create(ctx, pl); err != nil {
			t.Fatalf("Create playlist %d: %v", i, err)
		}
	}

	first, err := repo.ListForUser(ctx, userId, domain.PlaylistSortRecent, "", 2, 0)
	if err != nil {
		t.Fatalf("ListForUser(limit=2, offset=0): %v", err)
	}
	second, err := repo.ListForUser(ctx, userId, domain.PlaylistSortRecent, "", 2, 2)
	if err != nil {
		t.Fatalf("ListForUser(limit=2, offset=2): %v", err)
	}

	if len(first) != 2 || len(second) != 1 {
		t.Fatalf("page sizes = %d and %d, want 2 and 1", len(first), len(second))
	}
	seen := map[string]bool{}
	for _, ps := range append(first, second...) {
		if seen[ps.Playlist.ID.String()] {
			t.Errorf("playlist %s served by both pages", ps.Playlist.ID)
		}
		seen[ps.Playlist.ID.String()] = true
	}
	if len(seen) != 3 {
		t.Errorf("the two pages covered %d playlists, want all 3", len(seen))
	}
}

func TestPostgresPlaylistRepo_Delete(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)

	if err := repo.Create(ctx, pl); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	deleted, err := repo.Delete(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if !deleted {
		t.Error("Delete() deleted = false, want true")
	}

	got, _, err := repo.GetByID(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetByID after delete: %v", err)
	}
	if got != nil {
		t.Errorf("GetByID after delete returned non-nil: %v", got.ID)
	}

	deleted2, err := repo.Delete(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("second Delete() error = %v", err)
	}
	if deleted2 {
		t.Error("second Delete() deleted = true, want false (already gone)")
	}
}

func TestPostgresPlaylistRepo_AddAndRemoveTrack(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	trackRepo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)
	if err := playlistRepo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}

	track := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, track.ID(), userId)
	if _, _, err := trackRepo.Add(ctx, track); err != nil {
		t.Fatalf("Add track: %v", err)
	}

	if err := playlistRepo.AddTrack(ctx, userId, pl.ID, track.ID()); err != nil {
		t.Fatalf("AddTrack() error = %v", err)
	}

	gotPl, gotTracks, err := playlistRepo.GetWithTracks(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetWithTracks() error = %v", err)
	}
	if gotPl == nil {
		t.Fatal("GetWithTracks() returned nil playlist")
	}
	if len(gotTracks) != 1 {
		t.Fatalf("len(tracks) = %d, want 1", len(gotTracks))
	}
	if gotTracks[0].ID().UUID() != track.ID().UUID() {
		t.Errorf("track ID = %v, want %v", gotTracks[0].ID().UUID(), track.ID().UUID())
	}
	if len(gotPl.Tracks) != 1 {
		t.Fatalf("len(playlist.Tracks) = %d, want 1", len(gotPl.Tracks))
	}
	if gotPl.Tracks[0].Position != 0 {
		t.Errorf("track position = %d, want 0", gotPl.Tracks[0].Position)
	}

	removed, err := playlistRepo.RemoveTrack(ctx, userId, pl.ID, track.ID())
	if err != nil {
		t.Fatalf("RemoveTrack() error = %v", err)
	}
	if !removed {
		t.Fatal("RemoveTrack() removed = false, want true for a member")
	}

	gotPl2, gotTracks2, err := playlistRepo.GetWithTracks(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetWithTracks after remove: %v", err)
	}
	if gotPl2 == nil {
		t.Fatal("GetWithTracks after remove returned nil playlist")
	}
	if len(gotTracks2) != 0 {
		t.Errorf("len(tracks) after remove = %d, want 0", len(gotTracks2))
	}
}

func TestPostgresPlaylistRepo_ReorderTracks(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	trackRepo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)
	if err := playlistRepo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}

	trackIDs := make([]domain.TrackId, 3)
	for i := 0; i < 3; i++ {
		track := librarytest.Track(t, librarytest.WithUser(userId))
		cleanupTrack(t.Context(), t, pool, track.ID(), userId)
		if _, _, err := trackRepo.Add(ctx, track); err != nil {
			t.Fatalf("Add track %d: %v", i, err)
		}
		if err := playlistRepo.AddTrack(ctx, userId, pl.ID, track.ID()); err != nil {
			t.Fatalf("AddTrack %d: %v", i, err)
		}
		trackIDs[i] = track.ID()
	}

	reordered := []domain.PlaylistTrack{
		{TrackId: trackIDs[2], Position: 0},
		{TrackId: trackIDs[1], Position: 1},
		{TrackId: trackIDs[0], Position: 2},
	}
	if err := playlistRepo.ReorderTracks(ctx, userId, pl.ID, reordered); err != nil {
		t.Fatalf("ReorderTracks() error = %v", err)
	}

	gotPl, _, err := playlistRepo.GetWithTracks(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetWithTracks after reorder: %v", err)
	}
	if len(gotPl.Tracks) != 3 {
		t.Fatalf("len(tracks) = %d, want 3", len(gotPl.Tracks))
	}

	if gotPl.Tracks[0].TrackId.UUID() != trackIDs[2].UUID() {
		t.Errorf("position 0: track = %v, want %v", gotPl.Tracks[0].TrackId.UUID(), trackIDs[2].UUID())
	}
	if gotPl.Tracks[1].TrackId.UUID() != trackIDs[1].UUID() {
		t.Errorf("position 1: track = %v, want %v", gotPl.Tracks[1].TrackId.UUID(), trackIDs[1].UUID())
	}
	if gotPl.Tracks[2].TrackId.UUID() != trackIDs[0].UUID() {
		t.Errorf("position 2: track = %v, want %v", gotPl.Tracks[2].TrackId.UUID(), trackIDs[0].UUID())
	}
}

func TestPostgresPlaylistRepo_GetByID_NotFound(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	got, _, err := repo.GetByID(ctx, domain.PlaylistIdFromUUID(sharedids.Real()), userId)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got != nil {
		t.Errorf("GetByID() for missing playlist returned non-nil: %v", got.ID)
	}
}

const playlistTrackCap = 2000

const bulkMembershipSQL = `INSERT INTO playlist_tracks (playlist_id, track_id, position)
	SELECT $2, t.id, t.ord - 1
	FROM unnest($1::uuid[]) WITH ORDINALITY AS t(id, ord)`

func seedFilledPlaylist(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId sharedids.UserId, n int) (*domain.Playlist, []domain.TrackId) {
	t.Helper()
	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(ctx, t, pool, pl.ID, userId)
	if err := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics()).Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}
	ids := seedBulkTracks(ctx, t, pool, userId, n)
	if _, err := pool.Exec(ctx, bulkMembershipSQL, trackUUIDs(ids), pl.ID.UUID()); err != nil {
		t.Fatalf("seed %d playlist entries: %v", n, err)
	}
	return pl, ids
}

func TestPostgresPlaylistRepo_GetWithTracks_BoundedByLimit(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	const inserted = playlistTrackCap + 2
	pl, _ := seedFilledPlaylist(ctx, t, pool, userId, inserted)

	_, gotTracks, err := playlistRepo.GetWithTracks(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetWithTracks() error = %v", err)
	}
	if len(gotTracks) != playlistTrackCap {
		t.Fatalf("len(tracks) = %d, want %d (bounded by limit, %d inserted)",
			len(gotTracks), playlistTrackCap, inserted)
	}
}

func TestPostgresPlaylistRepo_AddTrack_TakesTheLastSlotThenRefuses(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedFilledPlaylist(ctx, t, pool, userId, playlistTrackCap-1)
	last := seedTrackForDB(ctx, t, pool, userId)
	if err := playlistRepo.AddTrack(ctx, userId, pl.ID, last); err != nil {
		t.Fatalf("AddTrack into the last slot: %v", err)
	}
	over := seedTrackForDB(ctx, t, pool, userId)

	err := playlistRepo.AddTrack(ctx, userId, pl.ID, over)

	if !errors.Is(err, domain.ErrPlaylistFull) {
		t.Fatalf("AddTrack past the cap: err = %v, want catalog.ErrPlaylistFull", err)
	}
	assertContiguousOrder(ctx, t, pool, pl.ID, append(ids, last))
}

func TestPostgresPlaylistRepo_AddTracks_RefusesTheWholeBatchPastTheCap(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedFilledPlaylist(ctx, t, pool, userId, playlistTrackCap-1)
	batch := []domain.TrackId{seedTrackForDB(ctx, t, pool, userId), seedTrackForDB(ctx, t, pool, userId)}

	added, err := playlistRepo.AddTracks(ctx, userId, pl.ID, batch)

	if !errors.Is(err, domain.ErrPlaylistFull) {
		t.Fatalf("AddTracks past the cap: err = %v, want catalog.ErrPlaylistFull", err)
	}
	if len(added) != 0 {
		t.Errorf("added = %v, want none", added)
	}
	assertContiguousOrder(ctx, t, pool, pl.ID, ids)
}

func TestPostgresPlaylistRepo_OverCapPlaylist_StaysReadableAndStopsGrowing(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedFilledPlaylist(ctx, t, pool, userId, playlistTrackCap+2)

	t.Run("still reads, bounded", func(t *testing.T) {
		order, found, err := playlistRepo.GetTrackOrder(ctx, pl.ID, userId)
		if err != nil || !found {
			t.Fatalf("GetTrackOrder = found %v, err %v; want true, nil", found, err)
		}
		if !reflect.DeepEqual(order, ids[:playlistTrackCap]) {
			t.Fatalf("order holds %d tracks, want the first %d of %d in order", len(order), playlistTrackCap, len(ids))
		}
	})

	t.Run("refuses a further add", func(t *testing.T) {
		err := playlistRepo.AddTrack(ctx, userId, pl.ID, seedTrackForDB(ctx, t, pool, userId))
		if !errors.Is(err, domain.ErrPlaylistFull) {
			t.Fatalf("AddTrack on an over-cap playlist: err = %v, want catalog.ErrPlaylistFull", err)
		}
	})

	t.Run("re-adding tracks it already holds is not refused", func(t *testing.T) {
		if err := playlistRepo.AddTrack(ctx, userId, pl.ID, ids[1]); !errors.Is(err, domain.ErrTrackAlreadyInPlaylist) {
			t.Errorf("AddTrack(member): err = %v, want catalog.ErrTrackAlreadyInPlaylist", err)
		}
		added, err := playlistRepo.AddTracks(ctx, userId, pl.ID, ids[:2])
		if err != nil || len(added) != 0 {
			t.Errorf("AddTracks(members) = (%v, %v), want none added and no error", added, err)
		}
	})

	t.Run("still removes", func(t *testing.T) {
		removed, err := playlistRepo.RemoveTrack(ctx, userId, pl.ID, ids[0])
		if err != nil || !removed {
			t.Fatalf("RemoveTrack = %v, %v; want true, nil", removed, err)
		}
	})
}

func TestPostgresPlaylistRepo_MembershipWrites_RefuseForeignOwner(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	victim := sharedids.NewUserId(sharedids.Real())
	attacker := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, victim)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, victim)
	if err := playlistRepo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}
	tracks := seedTracksForDB(ctx, t, pool, victim, 3)
	for _, id := range tracks[:2] {
		if err := playlistRepo.AddTrack(ctx, victim, pl.ID, id); err != nil {
			t.Fatalf("seed AddTrack: %v", err)
		}
	}
	outsider := tracks[2]

	snapshot := func(t *testing.T) []domain.PlaylistTrack {
		t.Helper()
		got, _, err := playlistRepo.GetWithTracks(ctx, pl.ID, victim)
		if err != nil || got == nil {
			t.Fatalf("GetWithTracks: playlist=%v err=%v", got, err)
		}
		return got.Tracks
	}
	before := snapshot(t)

	cases := []struct {
		name string
		call func() error
	}{
		{"AddTrack", func() error {
			return playlistRepo.AddTrack(ctx, attacker, pl.ID, outsider)
		}},
		{"AddTracks", func() error {
			_, err := playlistRepo.AddTracks(ctx, attacker, pl.ID, []domain.TrackId{outsider})
			return errtest.Surface(err)
		}},
		{"RemoveTrack", func() error {
			_, err := playlistRepo.RemoveTrack(ctx, attacker, pl.ID, tracks[0])
			return errtest.Surface(err)
		}},
		{"RemoveTracks", func() error {
			_, err := playlistRepo.RemoveTracks(ctx, attacker, pl.ID, []domain.TrackId{tracks[0], tracks[1]})
			return errtest.Surface(err)
		}},
		{"ReorderTracks", func() error {
			return playlistRepo.ReorderTracks(ctx, attacker, pl.ID, []domain.PlaylistTrack{
				{TrackId: tracks[1], Position: 0},
				{TrackId: tracks[0], Position: 1},
			})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireNotOwned(t, tc.name+" as non-owner", tc.call())
			if after := snapshot(t); !reflect.DeepEqual(after, before) {
				t.Fatalf("%s as non-owner mutated the playlist: before %v, after %v", tc.name, before, after)
			}
		})
	}

	t.Run("missing playlist", func(t *testing.T) {
		err := playlistRepo.AddTrack(ctx, victim, librarytest.NewPlaylistId(), outsider)
		requireNotOwned(t, "AddTrack to missing playlist", err)
	})
}

func requireNotOwned(t *testing.T, what string, err error) {
	t.Helper()
	if !errors.Is(err, domain.ErrPlaylistNotOwned) {
		t.Fatalf("%s: err = %v, want catalog.ErrPlaylistNotOwned", what, err)
	}
}

func TestPostgresPlaylistRepo_ConcurrentAddTrack_NoDuplicatePositions(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)
	if err := playlistRepo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}

	seed := seedTrackForDB(ctx, t, pool, userId)
	if err := playlistRepo.AddTrack(ctx, userId, pl.ID, seed); err != nil {
		t.Fatalf("AddTrack(seed): %v", err)
	}

	const concurrentAdds = 8
	trackIDs := seedTracksForDB(ctx, t, pool, userId, concurrentAdds)

	start := make(chan struct{})
	errs := make([]error, concurrentAdds)
	wg := timingtest.NewGroup(t)
	for i, id := range trackIDs {
		wg.Go(t.Context(), func() {
			<-start
			errs[i] = playlistRepo.AddTrack(ctx, userId, pl.ID, id)
		})
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent AddTrack %d: %v", i, err)
		}
	}

	positions := fetchPositions(ctx, t, pool, pl.ID)
	want := make([]int, concurrentAdds+1)
	for i := range want {
		want[i] = i
	}
	if !slices.Equal(positions, want) {
		t.Fatalf("positions = %v, want each of 0..%d exactly once (concurrent adds corrupted ordering)", positions, concurrentAdds)
	}
}

func TestPostgresPlaylistRepo_ConcurrentAddsRaceTheLastSlot_OneWins(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedFilledPlaylist(ctx, t, pool, userId, playlistTrackCap-1)

	const callers = 8
	contenders := make([]domain.TrackId, callers)
	for i := range contenders {
		contenders[i] = seedTrackForDB(ctx, t, pool, userId)
	}
	errs := make([]error, callers)
	start := make(chan struct{})
	wg := timingtest.NewGroup(t)
	for i, id := range contenders {
		wg.Go(t.Context(), func() {
			<-start
			errs[i] = playlistRepo.AddTrack(ctx, userId, pl.ID, id)
		})
	}
	close(start)
	wg.Wait()

	wins := 0
	for i, err := range errs {
		switch {
		case err == nil:
			wins++
		case !errors.Is(err, domain.ErrPlaylistFull):
			t.Fatalf("caller %d: err = %v, want nil or catalog.ErrPlaylistFull", i, err)
		}
	}
	if wins != 1 {
		t.Fatalf("%d callers took the last slot, want exactly 1", wins)
	}
	if got := fetchOrder(ctx, t, pool, pl.ID); len(got) != playlistTrackCap {
		t.Fatalf("playlist holds %d tracks, want %d (seeded %d)", len(got), playlistTrackCap, len(ids))
	}
}

type rendezvousRepo struct {
	*persistence.PostgresPlaylistRepository
	loaded  chan struct{}
	release chan struct{}
}

func (r *rendezvousRepo) Holding(ctx context.Context, playlistId domain.PlaylistId, userId sharedids.UserId, candidates []domain.TrackId) (domain.PlaylistHolding, bool, error) {
	holding, found, err := r.PostgresPlaylistRepository.Holding(ctx, playlistId, userId, candidates)
	if err != nil {
		return holding, found, fmt.Errorf("holding: %w", err)
	}
	r.loaded <- struct{}{}
	select {
	case <-r.release:
	case <-ctx.Done():
		return holding, found, fmt.Errorf("holding: %w", ctx.Err())
	}
	return holding, found, nil
}

func TestPlaylistMembershipService_TwoAddsFromTheSameSnapshotAtCapMinusOne_LeaveExactlyTheCap(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	pl, _ := seedFilledPlaylist(ctx, t, pool, userId, playlistTrackCap-1)
	first, second := seedTrackForDB(ctx, t, pool, userId), seedTrackForDB(ctx, t, pool, userId)

	repo := &rendezvousRepo{
		PostgresPlaylistRepository: persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics()),
		loaded:                     make(chan struct{}, 2),
		release:                    make(chan struct{}),
	}
	svc := service.MustNewPlaylistMembershipService(repo, persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), events.NoopPublisher(), clock.Now)
	errs := make([]error, 2)
	raceCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	wg := timingtest.NewGroup(t)
	for i, id := range []domain.TrackId{first, second} {
		wg.Go(raceCtx, func() {
			errs[i] = svc.AddTrack(raceCtx, userId, pl.ID, id)
		})
	}
	for range 2 {
		select {
		case <-repo.loaded:
		case <-raceCtx.Done():
			t.Fatalf("an add never reached the playlist read: %v", raceCtx.Err())
		}
	}
	close(repo.release)
	wg.Wait()

	wins := 0
	for i, err := range errs {
		switch {
		case err == nil:
			wins++
		case !errors.Is(err, domain.ErrPlaylistFull):
			t.Fatalf("add %d: err = %v, want nil or ErrPlaylistFull", i, err)
		}
	}
	if wins != 1 {
		t.Fatalf("%d adds succeeded after both saw room for one more, want exactly 1", wins)
	}
	if got := fetchOrder(ctx, t, pool, pl.ID); len(got) != playlistTrackCap {
		t.Fatalf("playlist holds %d tracks, want exactly %d", len(got), playlistTrackCap)
	}
}

func fetchOrder(ctx context.Context, t *testing.T, pool *pgxpool.Pool, playlistId domain.PlaylistId) []uuid.UUID {
	t.Helper()
	rows, err := pool.Query(ctx, `SELECT track_id FROM playlist_tracks WHERE playlist_id = $1 ORDER BY position`, playlistId.UUID())
	if err != nil {
		t.Fatalf("query order: %v", err)
	}
	defer rows.Close()
	var order []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("scan track_id: %v", err)
		}
		order = append(order, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows error: %v", err)
	}
	return order
}

func sameOrder(a []uuid.UUID, b []domain.TrackId) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i].UUID() {
			return false
		}
	}
	return true
}

func TestPostgresPlaylistRepo_ReorderTracks_WaitsForPlaylistLock(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedPlaylistWithTracks(ctx, t, pool, userId, 3)

	holder := dbtest.TxOn(t.Context(), t, pool)
	if _, err := holder.Exec(ctx, `SELECT 1 FROM playlists WHERE id = $1 FOR UPDATE`, pl.ID.UUID()); err != nil {
		t.Fatalf("take playlist lock: %v", err)
	}

	reversed := []domain.PlaylistTrack{
		{TrackId: ids[2], Position: 0},
		{TrackId: ids[1], Position: 1},
		{TrackId: ids[0], Position: 2},
	}
	done := make(chan error, 1)
	go func() { done <- playlistRepo.ReorderTracks(ctx, userId, pl.ID, reversed) }()

	holderPID := int(holder.Conn().PgConn().PID())
	timingtest.Until(t, 10*time.Second, "ReorderTracks to queue behind the playlist lock", func() bool {
		return dbtest.BlockedBy(t, pool, holderPID) >= 1
	})
	select {
	case err := <-done:
		t.Fatalf("ReorderTracks finished (err=%v) while the playlist lock was held; it must serialize behind it", err)
	default:
	}

	if err := holder.Commit(ctx); err != nil {
		t.Fatalf("commit holder tx: %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ReorderTracks after lock release: %v", err)
		}
	case <-timingtest.After(5 * time.Second):
		t.Fatal("ReorderTracks did not finish after the playlist lock was released")
	}

	want := []domain.TrackId{ids[2], ids[1], ids[0]}
	if got := fetchOrder(ctx, t, pool, pl.ID); !sameOrder(got, want) {
		t.Fatalf("order after reorder = %v, want %v", got, want)
	}
}

func TestPostgresPlaylistRepo_ConcurrentReorderTracks_Serialize(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	const n = 20
	pl, ids := seedPlaylistWithTracks(ctx, t, pool, userId, n)

	forward := make([]domain.PlaylistTrack, n)
	reverse := make([]domain.PlaylistTrack, n)
	forwardOrder := make([]domain.TrackId, n)
	reverseOrder := make([]domain.TrackId, n)
	for i := 0; i < n; i++ {
		forward[i] = domain.PlaylistTrack{TrackId: ids[i], Position: i}
		reverse[i] = domain.PlaylistTrack{TrackId: ids[n-1-i], Position: i}
		forwardOrder[i] = ids[i]
		reverseOrder[i] = ids[n-1-i]
	}

	const rounds = 25
	for round := 0; round < rounds; round++ {
		start := make(chan struct{})
		wg := timingtest.NewGroup(t)
		errs := make([]error, 2)
		for k, tracks := range [][]domain.PlaylistTrack{forward, reverse} {
			wg.Go(t.Context(), func() {
				<-start
				errs[k] = playlistRepo.ReorderTracks(ctx, userId, pl.ID, tracks)
			})
		}
		close(start)
		wg.Wait()

		for k, err := range errs {
			if err != nil {
				t.Fatalf("round %d: concurrent ReorderTracks %d: %v", round, k, err)
			}
		}
		got := fetchOrder(ctx, t, pool, pl.ID)
		if !sameOrder(got, forwardOrder) && !sameOrder(got, reverseOrder) {
			t.Fatalf("round %d: final order is a blend of both reorders: %v", round, got)
		}
	}
}

func fetchPositions(ctx context.Context, t *testing.T, pool *pgxpool.Pool, playlistId domain.PlaylistId) []int {
	t.Helper()
	rows, err := pool.Query(ctx, `SELECT position FROM playlist_tracks WHERE playlist_id = $1`, playlistId.UUID())
	if err != nil {
		t.Fatalf("query positions: %v", err)
	}
	defer rows.Close()
	var positions []int
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			t.Fatalf("scan position: %v", err)
		}
		positions = append(positions, p)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows error: %v", err)
	}
	sort.Ints(positions)
	return positions
}

func positionPlan(ids []domain.TrackId) []domain.PlaylistTrack {
	plan := make([]domain.PlaylistTrack, len(ids))
	for i, id := range ids {
		plan[i] = domain.PlaylistTrack{TrackId: id, Position: i}
	}
	return plan
}

func assertPositionsAreContiguous(ctx context.Context, t *testing.T, pool *pgxpool.Pool, playlistId domain.PlaylistId, want int) {
	t.Helper()
	positions := fetchPositions(ctx, t, pool, playlistId)
	if len(positions) != want {
		t.Fatalf("row count = %d, want %d", len(positions), want)
	}
	for i, p := range positions {
		if p != i {
			t.Fatalf("positions = %v, want the contiguous run 0..%d", positions, want-1)
		}
	}
}

func TestPostgresPlaylistRepo_ReorderTracks_RefusesAPlanStaleFromARemoveAndAdd(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	pl, ids := seedPlaylistWithTracks(ctx, t, pool, userId, 3)
	plan := positionPlan(ids)

	if _, err := repo.RemoveTrack(ctx, userId, pl.ID, ids[0]); err != nil {
		t.Fatalf("RemoveTrack: %v", err)
	}
	addTrackToPlaylist(ctx, t, pool, userId, pl.ID)

	err := repo.ReorderTracks(ctx, userId, pl.ID, plan)

	if !errors.Is(err, domain.ErrPlaylistChangedDuringReorder) {
		t.Fatalf("ReorderTracks error = %v, want %v", err, domain.ErrPlaylistChangedDuringReorder)
	}
	assertPositionsAreContiguous(ctx, t, pool, pl.ID, 3)
}

func TestPostgresPlaylistRepo_ReorderTracks_RefusesAPlanStaleFromARemove(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	pl, ids := seedPlaylistWithTracks(ctx, t, pool, userId, 3)
	plan := positionPlan(ids)

	if _, err := repo.RemoveTrack(ctx, userId, pl.ID, ids[0]); err != nil {
		t.Fatalf("RemoveTrack: %v", err)
	}

	err := repo.ReorderTracks(ctx, userId, pl.ID, plan)

	if !errors.Is(err, domain.ErrPlaylistChangedDuringReorder) {
		t.Fatalf("ReorderTracks error = %v, want %v", err, domain.ErrPlaylistChangedDuringReorder)
	}
	assertPositionsAreContiguous(ctx, t, pool, pl.ID, 2)
}

func TestPostgresPlaylistRepo_ReorderTracks_AcceptsAPlanForAnOverCapPlaylist(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedFilledPlaylist(ctx, t, pool, userId, playlistTrackCap+2)

	capped, _, err := repo.GetTrackOrder(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetTrackOrder: %v", err)
	}
	reversed := slices.Clone(capped)
	slices.Reverse(reversed)

	if err := repo.ReorderTracks(ctx, userId, pl.ID, positionPlan(reversed)); err != nil {
		t.Fatalf("ReorderTracks: %v", err)
	}
	want := slices.Clone(ids[:playlistTrackCap])
	slices.Reverse(want)
	want = append(want, ids[playlistTrackCap:]...)
	if got := fetchOrder(ctx, t, pool, pl.ID); !sameOrder(got, want) {
		t.Fatalf("order after reorder does not reverse the first %d and keep the tail", playlistTrackCap)
	}
}

func addTrackToPlaylist(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId sharedids.UserId, playlistId domain.PlaylistId) {
	t.Helper()
	tr := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(ctx, t, pool, tr.ID(), userId)
	if _, _, err := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()).Add(ctx, tr); err != nil {
		t.Fatalf("Add track: %v", err)
	}
	if err := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics()).AddTrack(ctx, userId, playlistId, tr.ID()); err != nil {
		t.Fatalf("AddTrack: %v", err)
	}
}

func TestPostgresPlaylistRepo_AddsRefuseAVanishedTrack(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)
	if err := repo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}
	vanished := vanishedTrackId(ctx, t, pool, userId)

	adds := []struct {
		name string
		add  func() error
	}{
		{"AddTrack", func() error { return repo.AddTrack(ctx, userId, pl.ID, vanished) }},
		{"AddTracks", func() error {
			_, err := repo.AddTracks(ctx, userId, pl.ID, []domain.TrackId{vanished})
			return errtest.Surface(err)
		}},
	}
	for _, tt := range adds {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.add()

			if !errors.Is(err, domain.ErrTrackMissing) {
				t.Fatalf("error = %v, want %v", err, domain.ErrTrackMissing)
			}
		})
	}
}

func vanishedTrackId(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId sharedids.UserId) domain.TrackId {
	t.Helper()
	tr := librarytest.Track(t, librarytest.WithUser(userId))
	if _, _, err := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()).Add(ctx, tr); err != nil {
		t.Fatalf("Add track: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM tracks WHERE id = $1`, tr.ID().UUID()); err != nil {
		t.Fatalf("delete track: %v", err)
	}
	return tr.ID()
}

func TestPostgresPlaylistRepo_Update_RefusesAVanishedPlaylist(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, userId)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, userId)
	if err := repo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}
	if _, err := repo.Delete(ctx, pl.ID, userId); err != nil {
		t.Fatalf("Delete playlist: %v", err)
	}

	renamed := *pl
	renamed.Name = "Renamed"
	err := repo.Update(ctx, &renamed)

	if !errors.Is(err, domain.ErrPlaylistNotOwned) {
		t.Fatalf("Update error = %v, want %v", err, domain.ErrPlaylistNotOwned)
	}
	got, _, err := repo.GetByID(ctx, pl.ID, userId)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != nil {
		t.Fatalf("GetByID returned %v, want nil: the update resurrected a deleted playlist", got)
	}
}

func TestPostgresPlaylistRepo_Update_RefusesAnotherUsersPlaylist(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	owner := sharedids.NewUserId(sharedids.Real())
	stranger := sharedids.NewUserId(sharedids.Real())

	pl := newTestPlaylistForDB(t, owner)
	cleanupPlaylist(t.Context(), t, pool, pl.ID, owner)
	if err := repo.Create(ctx, pl); err != nil {
		t.Fatalf("Create playlist: %v", err)
	}

	stolen := *pl
	stolen.UserId = stranger
	stolen.Name = "Renamed"
	err := repo.Update(ctx, &stolen)

	if !errors.Is(err, domain.ErrPlaylistNotOwned) {
		t.Fatalf("Update error = %v, want %v", err, domain.ErrPlaylistNotOwned)
	}
	got, _, err := repo.GetByID(ctx, pl.ID, owner)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got == nil || got.Name != pl.Name {
		t.Fatalf("name after refused rename = %v, want %q", got, pl.Name)
	}
}

type rowCounter struct {
	mu      sync.Mutex
	maxRead int
	written int
}

func (c *rowCounter) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.maxRead, c.written = 0, 0
}

func (c *rowCounter) snapshot() (maxRead, written int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.maxRead, c.written
}

func (c *rowCounter) requireCost(t *testing.T, what string, playlistLen, maxReadAllowed, wantWritten int) {
	t.Helper()
	maxRead, written := c.snapshot()
	if maxRead > maxReadAllowed || written != wantWritten {
		t.Fatalf("%s on a %d-track playlist: max rows read by one statement = %d (want <= %d), rows written = %d (want %d)",
			what, playlistLen, maxRead, maxReadAllowed, written, wantWritten)
	}
}

func requireNoError(t *testing.T, what string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

func (c *rowCounter) record(tag pgconn.CommandTag, err error) {
	if err != nil {
		return
	}
	n := int(tag.RowsAffected())
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case tag.Select():
		if n > c.maxRead {
			c.maxRead = n
		}
	case tag.Insert(), tag.Update(), tag.Delete():
		c.written += n
	}
}

func (c *rowCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}

func (c *rowCounter) TraceQueryEnd(_ context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	c.record(data.CommandTag, data.Err)
}

func (c *rowCounter) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	return ctx
}

func (c *rowCounter) TraceBatchQuery(_ context.Context, _ *pgx.Conn, data pgx.TraceBatchQueryData) {
	c.record(data.CommandTag, data.Err)
}

func (c *rowCounter) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData) {}

func rowCountingPool(t *testing.T) (*pgxpool.Pool, *rowCounter) {
	t.Helper()
	counter := &rowCounter{}
	return dbtest.TracedPool(t, counter), counter
}

func assertContiguousOrder(ctx context.Context, t *testing.T, pool *pgxpool.Pool, playlistId domain.PlaylistId, want []domain.TrackId) {
	t.Helper()
	if got := fetchOrder(ctx, t, pool, playlistId); !sameOrder(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	positions := fetchPositions(ctx, t, pool, playlistId)
	for i, p := range positions {
		if p != i {
			t.Fatalf("positions are not contiguous: %v", positions)
		}
	}
}

func without(ids []domain.TrackId, drop ...domain.TrackId) []domain.TrackId {
	skip := make(map[domain.TrackId]bool, len(drop))
	for _, id := range drop {
		skip[id] = true
	}
	out := make([]domain.TrackId, 0, len(ids))
	for _, id := range ids {
		if !skip[id] {
			out = append(out, id)
		}
	}
	return out
}

func TestPlaylistMembership_SingleTrackMutationCost_IsBoundedByTheChange(t *testing.T) {
	pool := dbtest.Pool(t)
	countedPool, counter := rowCountingPool(t)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	const n = 40
	pl, ids := seedPlaylistWithTracks(ctx, t, pool, userId, n)
	svc := service.MustNewPlaylistMembershipService(persistence.NewPostgresPlaylistRepository(countedPool, librarytest.DiscardDBCallMetrics()), persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), events.NoopPublisher(), clock.Now)
	trackRepo := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())

	parent := t
	newTrack := func(t *testing.T) domain.TrackId {
		t.Helper()
		tr := librarytest.Track(t, librarytest.WithUser(userId))
		cleanupTrack(ctx, parent, pool, tr.ID(), userId)
		if _, _, err := trackRepo.Add(ctx, tr); err != nil {
			t.Fatalf("Add track: %v", err)
		}
		return tr.ID()
	}
	order := append([]domain.TrackId(nil), ids...)

	t.Run("AddTrack reads no track list and writes one row", func(t *testing.T) {
		fresh := newTrack(t)
		counter.reset()
		requireNoError(t, "AddTrack", svc.AddTrack(ctx, userId, pl.ID, fresh))
		counter.requireCost(t, "AddTrack", len(order), 1, 1)
		order = append(order, fresh)
		assertContiguousOrder(ctx, t, pool, pl.ID, order)
	})

	t.Run("AddTrack of a member reads no track list and writes nothing", func(t *testing.T) {
		counter.reset()
		err := svc.AddTrack(ctx, userId, pl.ID, order[3])
		if !errors.Is(err, domain.ErrTrackAlreadyInPlaylist) {
			t.Fatalf("AddTrack(duplicate) err = %v, want ErrTrackAlreadyInPlaylist", err)
		}
		counter.requireCost(t, "duplicate AddTrack", len(order), 1, 0)
		assertContiguousOrder(ctx, t, pool, pl.ID, order)
	})

	t.Run("RemoveTrack rewrites only the tail", func(t *testing.T) {
		victim := order[len(order)-4]
		counter.reset()
		requireNoError(t, "RemoveTrack", svc.RemoveTrack(ctx, userId, pl.ID, victim))
		counter.requireCost(t, "RemoveTrack near the end", len(order), 1, 4)
		order = without(order, victim)
		assertContiguousOrder(ctx, t, pool, pl.ID, order)
	})

	t.Run("RemoveTrack of a non-member writes nothing", func(t *testing.T) {
		counter.reset()
		requireNoError(t, "RemoveTrack(non-member)", svc.RemoveTrack(ctx, userId, pl.ID, librarytest.NewTrackId()))
		counter.requireCost(t, "RemoveTrack(non-member)", len(order), 1, 0)
		assertContiguousOrder(ctx, t, pool, pl.ID, order)
	})

	t.Run("RemoveTracks rewrites only the tail behind the first removed slot", func(t *testing.T) {
		last := len(order) - 1
		first, second := order[last-6], order[last-2]
		counter.reset()
		removed, err := svc.RemoveTracks(ctx, userId, pl.ID, []domain.TrackId{second, first, librarytest.NewTrackId(), second})
		requireNoError(t, "RemoveTracks", err)
		if removed != 2 {
			t.Fatalf("removed = %d, want 2", removed)
		}
		counter.requireCost(t, "RemoveTracks near the end", len(order), 2, 7)
		order = without(order, first, second)
		assertContiguousOrder(ctx, t, pool, pl.ID, order)
	})

	t.Run("Reorder rewrites only the moved rows", func(t *testing.T) {
		reordered := append([]domain.TrackId(nil), order...)
		reordered[5], reordered[6] = reordered[6], reordered[5]
		counter.reset()
		requireNoError(t, "Reorder", svc.Reorder(ctx, userId, pl.ID, reordered))
		_, written := counter.snapshot()
		if written != 2 {
			t.Fatalf("Reorder swapping two tracks of %d: rows written = %d, want 2", len(order), written)
		}
		order = reordered
		assertContiguousOrder(ctx, t, pool, pl.ID, order)
	})

	t.Run("AddTracks reads no track list and appends only new tracks", func(t *testing.T) {
		a, b := newTrack(t), newTrack(t)
		counter.reset()
		added, err := svc.AddTracks(ctx, userId, pl.ID, []domain.TrackId{a, order[0], a, b})
		requireNoError(t, "AddTracks", err)
		if added != 2 {
			t.Fatalf("added = %d, want 2", added)
		}
		counter.requireCost(t, "AddTracks", len(order), 2, 2)
		order = append(order, a, b)
		assertContiguousOrder(ctx, t, pool, pl.ID, order)
	})
}

func TestPostgresPlaylistRepo_ConcurrentDuplicateAddTrack_OneWins(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedPlaylistWithTracks(ctx, t, pool, userId, 1)
	tr := librarytest.Track(t, librarytest.WithUser(userId))
	cleanupTrack(t.Context(), t, pool, tr.ID(), userId)
	if _, _, err := persistence.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()).Add(ctx, tr); err != nil {
		t.Fatalf("Add track: %v", err)
	}

	const callers = 8
	errs := make([]error, callers)
	start := make(chan struct{})
	wg := timingtest.NewGroup(t)
	for i := range errs {
		wg.Go(t.Context(), func() {
			<-start
			errs[i] = playlistRepo.AddTrack(ctx, userId, pl.ID, tr.ID())
		})
	}
	close(start)
	wg.Wait()

	wins := 0
	for i, err := range errs {
		switch {
		case err == nil:
			wins++
		case !errors.Is(err, domain.ErrTrackAlreadyInPlaylist):
			t.Fatalf("caller %d: err = %v, want nil or ErrTrackAlreadyInPlaylist", i, err)
		}
	}
	if wins != 1 {
		t.Fatalf("%d callers added the track, want exactly 1", wins)
	}
	assertContiguousOrder(ctx, t, pool, pl.ID, []domain.TrackId{ids[0], tr.ID()})
}

func TestPostgresPlaylistRepo_RemoveTracks_KeepsOrderAcrossGaps(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedPlaylistWithTracks(ctx, t, pool, userId, 8)
	if _, err := pool.Exec(ctx,
		`DELETE FROM playlist_tracks WHERE playlist_id = $1 AND track_id = ANY($2)`,
		pl.ID.UUID(), []uuid.UUID{ids[1].UUID(), ids[4].UUID()},
	); err != nil {
		t.Fatalf("punch gaps: %v", err)
	}

	removed, err := playlistRepo.RemoveTracks(ctx, userId, pl.ID, []domain.TrackId{ids[5], ids[2], ids[1], ids[5]})
	if err != nil {
		t.Fatalf("RemoveTracks: %v", err)
	}
	if want := []domain.TrackId{ids[5], ids[2]}; !reflect.DeepEqual(removed, want) {
		t.Fatalf("removed = %v, want %v", removed, want)
	}
	want := []domain.TrackId{ids[0], ids[3], ids[6], ids[7]}
	if got := fetchOrder(ctx, t, pool, pl.ID); !sameOrder(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	gone, err := playlistRepo.RemoveTrack(ctx, userId, pl.ID, ids[3])
	if err != nil || !gone {
		t.Fatalf("RemoveTrack(member) = %v, %v; want true, nil", gone, err)
	}
	want = []domain.TrackId{ids[0], ids[6], ids[7]}
	if got := fetchOrder(ctx, t, pool, pl.ID); !sameOrder(got, want) {
		t.Fatalf("order after RemoveTrack = %v, want %v", got, want)
	}
}

func TestPostgresPlaylistRepo_MembershipReads_AreOwnerScoped(t *testing.T) {
	pool := dbtest.Pool(t)
	playlistRepo := persistence.NewPostgresPlaylistRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()
	owner := sharedids.NewUserId(sharedids.Real())
	stranger := sharedids.NewUserId(sharedids.Real())

	pl, ids := seedPlaylistWithTracks(ctx, t, pool, owner, 3)
	empty := newTestPlaylistForDB(t, owner)
	cleanupPlaylist(t.Context(), t, pool, empty.ID, owner)
	if err := playlistRepo.Create(ctx, empty); err != nil {
		t.Fatalf("Create empty playlist: %v", err)
	}

	cases := []struct {
		name      string
		id        domain.PlaylistId
		user      sharedids.UserId
		wantFound bool
		wantOrder []domain.TrackId
	}{
		{"owned", pl.ID, owner, true, ids},
		{"owned and empty", empty.ID, owner, true, []domain.TrackId{}},
		{"foreign", pl.ID, stranger, false, nil},
		{"missing", librarytest.NewPlaylistId(), owner, false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exists, err := playlistRepo.Exists(ctx, tc.id, tc.user)
			if err != nil || exists != tc.wantFound {
				t.Fatalf("Exists = %v, %v; want %v, nil", exists, err, tc.wantFound)
			}
			order, found, err := playlistRepo.GetTrackOrder(ctx, tc.id, tc.user)
			if err != nil || found != tc.wantFound {
				t.Fatalf("GetTrackOrder found = %v, err = %v; want %v, nil", found, err, tc.wantFound)
			}
			if tc.wantFound && !reflect.DeepEqual(order, tc.wantOrder) {
				t.Fatalf("GetTrackOrder = %v, want %v", order, tc.wantOrder)
			}
		})
	}
}

func TestPostgresPlaylistRepo_TransientFailuresAreClassified(t *testing.T) {
	repo := persistence.NewPostgresPlaylistRepository(unreachablePool(t), librarytest.DiscardDBCallMetrics())
	userId := sharedids.NewUserId(sharedids.Real())
	playlistId := librarytest.NewPlaylistId()
	ctx, cancel := context.WithDeadline(t.Context(), clock.Now().Add(-time.Second))
	t.Cleanup(cancel)

	cases := []struct {
		name string
		call func() error
	}{
		{"list", func() error {
			_, err := repo.ListForUser(ctx, userId, domain.PlaylistSortRecent, "", 10, 0)
			return errtest.Surface(err)
		}},
		{"get with tracks", func() error { _, _, err := repo.GetWithTracks(ctx, playlistId, userId); return errtest.Surface(err) }},
		{"add track", func() error { return repo.AddTrack(ctx, userId, playlistId, librarytest.NewTrackId()) }},
		{"create", func() error { return repo.Create(ctx, newTestPlaylistForDB(t, userId)) }},
		{"exists", func() error { _, err := repo.Exists(ctx, playlistId, userId); return errtest.Surface(err) }},
		{"track order", func() error { _, _, err := repo.GetTrackOrder(ctx, playlistId, userId); return errtest.Surface(err) }},
		{"delete", func() error { _, err := repo.Delete(ctx, playlistId, userId); return errtest.Surface(err) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, domain.ErrDBTransient) {
				t.Fatalf("err = %v, want catalog.ErrDBTransient", err)
			}
		})
	}
}
