package persistence_test

import (
	"altune/go-api/internal/search/internal/adapters/persistence"
	"altune/go-api/internal/search/internal/contracttest"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newUnreleasedArtist(ctx context.Context, t *testing.T, pool *pgxpool.Pool, store *persistence.PostgresUnreleasedStore) ports.UnreleasedArtistKey {
	t.Helper()
	key := ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "it-" + ids.Real().String()}
	if err := store.Record(ctx, key, "Artist "+key.ExternalID, map[domain.ProviderName]string{domain.ProviderMusicBrainz: "mb"}); err != nil {
		t.Fatalf("Record: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM unreleased_artists WHERE provider = $1 AND external_id = $2`, key.Provider.String(), key.ExternalID)
	})
	return key
}

func unreleasedTitles(songs []domain.UnreleasedSong) []string {
	out := make([]string, len(songs))
	for i, s := range songs {
		out[i] = s.Title
	}
	return out
}

type postgresUnreleasedUnderContract struct {
	*persistence.PostgresUnreleasedStore
	pool *pgxpool.Pool
}

func (p postgresUnreleasedUnderContract) NewRecordedArtist(t *testing.T) ports.UnreleasedArtistKey {
	return newUnreleasedArtist(t.Context(), t, p.pool, p.PostgresUnreleasedStore)
}

func (p postgresUnreleasedUnderContract) NewUnrecordedArtist(*testing.T) ports.UnreleasedArtistKey {
	return ports.UnreleasedArtistKey{Provider: domain.ProviderDeezer, ExternalID: "it-" + ids.Real().String()}
}

func TestPostgresUnreleasedStore_KeepsTheStoreContract(t *testing.T) {
	pool := dbtest.Pool(t)
	contracttest.UnreleasedStoreContract(t, func(*testing.T) contracttest.UnreleasedStoreUnderTest {
		return postgresUnreleasedUnderContract{PostgresUnreleasedStore: persistence.NewPostgresUnreleasedStore(pool), pool: pool}
	})
}

func TestUnreleasedStoreWrite(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresUnreleasedStore(pool)
	ctx := t.Context()
	key := newUnreleasedArtist(t.Context(), t, pool, store)

	if _, _, built, _, err := store.Read(ctx, key); err != nil || built {
		t.Fatalf("Read before any write: built=%v err=%v", built, err)
	}

	t0 := clock.Now().Add(-time.Hour).UTC().Truncate(time.Microsecond)
	first := []domain.UnreleasedSong{{Title: "A"}, {Title: "B"}, {Title: "C"}}
	if err := store.Write(ctx, key, first, true, t0, 1); err != nil {
		t.Fatalf("Write: %v", err)
	}
	songs, complete, built, _, err := store.Read(ctx, key)
	if err != nil || !built || !complete || len(songs) != 3 || songs[0].Title != "A" || songs[2].Title != "C" {
		t.Fatalf("Read = %v complete=%v built=%v err=%v", unreleasedTitles(songs), complete, built, err)
	}

	if err := store.Write(ctx, key, []domain.UnreleasedSong{{Title: "Stale"}}, false, t0.Add(-time.Minute), 1); err != nil {
		t.Fatalf("stale Write: %v", err)
	}
	songs, complete, _, _, _ = store.Read(ctx, key)
	if len(songs) != 3 || !complete {
		t.Errorf("stale write changed the store: %v complete=%v", unreleasedTitles(songs), complete)
	}

	if err := store.Write(ctx, key, []domain.UnreleasedSong{{Title: "D"}}, false, t0.Add(time.Minute), 1); err != nil {
		t.Fatalf("newer Write: %v", err)
	}
	songs, complete, _, _, _ = store.Read(ctx, key)
	if len(songs) != 1 || songs[0].Title != "D" || complete {
		t.Errorf("newer write = %v complete=%v, want [D] incomplete", unreleasedTitles(songs), complete)
	}
}

func TestUnreleasedStoreDue(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresUnreleasedStore(pool)
	ctx := t.Context()
	now := clock.Now().UTC()

	if _, err := pool.Exec(ctx, `UPDATE unreleased_artists SET last_requested_at = now() - interval '60 days'`); err != nil {
		t.Fatalf("park existing artists: %v", err)
	}

	seed := func(attempted time.Time, built *time.Time, complete bool, songCount int, requested time.Time) ports.UnreleasedArtistKey {
		key := newUnreleasedArtist(ctx, t, pool, store)
		if _, err := pool.Exec(ctx,
			`UPDATE unreleased_artists SET attempted_at = $3, built_at = $4, complete = $5, song_count = $6, last_requested_at = $7
			 WHERE provider = $1 AND external_id = $2`,
			key.Provider.String(), key.ExternalID, attempted, built, complete, songCount, requested); err != nil {
			t.Fatalf("seed: %v", err)
		}
		return key
	}
	ago := func(d time.Duration) *time.Time { v := now.Add(-d); return &v }

	oldest := seed(now.Add(-5*time.Hour), nil, false, 0, now)
	middle := seed(now.Add(-3*time.Hour), ago(200*time.Hour), true, 4, now)
	newest := seed(now.Add(-2*time.Hour), ago(2*time.Hour), false, 0, now)
	seed(now.Add(-10*time.Minute), nil, false, 0, now)
	seed(now.Add(-9*time.Hour), ago(24*time.Hour), true, 4, now)
	seed(now.Add(-9*time.Hour), ago(10*time.Minute), false, 0, now)
	seed(now.Add(-9*time.Hour), nil, false, 0, now.Add(-31*24*time.Hour))

	due, err := store.Due(ctx, now, 2)
	if err != nil {
		t.Fatalf("Due: %v", err)
	}
	if len(due) != 2 || due[0].Key != oldest || due[1].Key != middle {
		t.Fatalf("Due(limit 2) = %+v, want [oldest middle]", due)
	}
	if due[0].KnownIDs[domain.ProviderMusicBrainz] != "mb" {
		t.Errorf("KnownIDs = %v", due[0].KnownIDs)
	}

	due, err = store.Due(ctx, now, 10)
	if err != nil {
		t.Fatalf("Due: %v", err)
	}
	if len(due) != 1 || due[0].Key != newest {
		t.Fatalf("second Due = %+v, want only newest (others just stamped)", due)
	}
}

func TestUnreleasedStoreBuildVersion(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresUnreleasedStore(pool)
	ctx := t.Context()
	key := newUnreleasedArtist(t.Context(), t, pool, store)

	t0 := clock.Now().Add(-time.Hour).UTC().Truncate(time.Microsecond)
	if err := store.Write(ctx, key, []domain.UnreleasedSong{{Title: "A"}}, true, t0, 3); err != nil {
		t.Fatalf("Write: %v", err)
	}
	_, _, built, version, err := store.Read(ctx, key)
	if err != nil || !built || version != 3 {
		t.Errorf("Read = built=%v version=%d err=%v, want built at version 3", built, version, err)
	}
}

func unreleasedSearchKeys(t *testing.T, pool *pgxpool.Pool, key ports.UnreleasedArtistKey) []*string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT search_key FROM unreleased_songs WHERE provider = $1 AND external_id = $2 ORDER BY position`, key.Provider.String(), key.ExternalID)
	if err != nil {
		t.Fatalf("read keys: %v", err)
	}
	defer rows.Close()
	var keys []*string
	for rows.Next() {
		var k *string
		if err := rows.Scan(&k); err != nil {
			t.Fatalf("scan key: %v", err)
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate keys: %v", err)
	}
	return keys
}

func TestUnreleasedSearch_RanksBySimilarityAndMatchesTyposAndAccents(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresUnreleasedStore(pool)
	ctx := t.Context()
	key := newUnreleasedArtist(t.Context(), t, pool, store)
	songs := []domain.UnreleasedSong{
		{Title: "Magnolia Sessions Extended", Quality: "lossless"},
		{Title: "Magnólia"},
		{Title: "Unrelated Title"},
	}
	if err := store.Write(ctx, key, songs, true, clock.Now().UTC(), 1); err != nil {
		t.Fatalf("Write: %v", err)
	}

	keys := unreleasedSearchKeys(t, pool, key)
	if len(keys) != 3 || keys[1] == nil || *keys[1] != domain.TitleKey("Magnólia") {
		t.Fatalf("search keys = %v, want the title key written for every row", keys)
	}

	for _, query := range []string{"magnolia", "magnoila", "MAGNÓLIA"} {
		hits, err := store.Search(ctx, query, 20)
		if err != nil {
			t.Fatalf("Search(%q): %v", query, err)
		}
		if len(hits) == 0 || hits[0].Song.Title != "Magnólia" || hits[0].Artist != key || hits[0].ArtistName == "" {
			t.Errorf("Search(%q) = %+v, want Magnólia first with its artist", query, hits)
		}
		for _, h := range hits {
			if h.Song.Title == "Unrelated Title" {
				t.Errorf("Search(%q) returned the unrelated title", query)
			}
		}
	}
}
