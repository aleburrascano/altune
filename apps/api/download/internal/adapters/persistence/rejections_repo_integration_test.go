package persistence_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func mustTrackId(s string) ids.TrackId {
	id, err := ids.ParseTrackId(s)
	if err != nil {
		panic(err)
	}
	return id
}

func activeKeys(ctx context.Context, store *persistence.PostgresRejectionStore, trackID string, since time.Time) ([]string, error) {
	prior, err := store.Active(ctx, mustTrackId(trackID), since)
	keys := make([]string, len(prior))
	for i, p := range prior {
		keys[i] = string(p.SourceKey)
	}
	return keys, errtest.Surface(err)
}

func TestPostgresRejectionStore_ActiveReturnsTheRecordedBasis(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()
	basis := core.RejectionBasis{ExpectedSeconds: 322.5, ReferenceMBID: "mbid-1"}

	if _, err := pool.Exec(ctx,
		`INSERT INTO download_rejections (track_id, track_uuid, source_key, reason, rejected_at) VALUES ($1::text, $1::text::uuid, 'legacy', 'duration', now())`,
		trackID); err != nil {
		t.Fatalf("seed legacy rejection: %v", err)
	}
	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "with-basis", Reason: "duration", Basis: basis},
	}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	prior, err := store.Active(ctx, mustTrackId(trackID), clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("Active(...) = %v, want nil", err)
	}
	if len(prior) != 2 || prior[0].SourceKey != "legacy" || prior[1].SourceKey != "with-basis" {
		t.Fatalf("Active(...) = %+v, want [legacy with-basis]", prior)
	}
	if prior[0].Basis != nil {
		t.Errorf("legacy basis = %+v, want nil for a NULL basis", *prior[0].Basis)
	}
	if prior[1].Basis == nil || *prior[1].Basis != basis {
		t.Errorf("recorded basis = %v, want %+v", prior[1].Basis, basis)
	}
}

func TestPostgresRejectionStore_RecordThenActiveKeysReturnsRecordedKeys(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()

	err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "no_match", Detail: "bad hash"},
		{TrackID: mustTrackId(trackID), SourceKey: "source-b", Reason: "checksum_mismatch"},
	})
	if err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, trackID, clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	if len(keys) != 2 || keys[0] != "source-a" || keys[1] != "source-b" {
		t.Errorf("ActiveKeys(...) = %v, want [source-a source-b]", keys)
	}
}

func TestPostgresRejectionStore_AnUpperCaseTrackIdFindsTheRowRecordedFromTheTypedId(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	lower := insertFailedTrack(t, pool).ID.String()

	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(strings.ToUpper(lower)), SourceKey: "source-a", Reason: "no_match"},
	}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, strings.ToUpper(lower), clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("Active(...) = %v, want nil", err)
	}
	if len(keys) != 1 || keys[0] != "source-a" {
		t.Errorf("Active(upper-case id) = %v, want [source-a]", keys)
	}
}

func TestPostgresRejectionStore_RecordUpsertsOnTrackAndSourceKey(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()

	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "no_match", Detail: "first"},
	}); err != nil {
		t.Fatalf("first Record(...) = %v, want nil", err)
	}
	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "checksum_mismatch", Detail: "second"},
	}); err != nil {
		t.Fatalf("second Record(...) = %v, want nil", err)
	}

	rows, err := pool.Query(ctx, `SELECT reason, detail FROM download_rejections WHERE track_id = $1 AND source_key = $2`, trackID, "source-a")
	if err != nil {
		t.Fatalf("query download_rejections: %v", err)
	}
	defer rows.Close()

	var got int
	var reason, detail string
	for rows.Next() {
		got++
		if err := rows.Scan(&reason, &detail); err != nil {
			t.Fatalf("scan download_rejections row: %v", err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate download_rejections rows: %v", err)
	}
	if got != 1 {
		t.Fatalf("got %d rows for (track_id, source_key), want 1 (upsert)", got)
	}
	if reason != "checksum_mismatch" || detail != "second" {
		t.Errorf("row = (reason=%q, detail=%q), want (reason=%q, detail=%q) from the later Record", reason, detail, "checksum_mismatch", "second")
	}
}

func activeKeysAfterStaleThenRecord(t *testing.T, staleKey string, recorded core.CandidateRejectionRecord) []string {
	t.Helper()
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()

	if _, err := pool.Exec(ctx,
		`INSERT INTO download_rejections (track_id, track_uuid, source_key, reason, rejected_at) VALUES ($1::text, $1::text::uuid, $2, $3, now() - interval '31 days')`,
		trackID, staleKey, "no_match"); err != nil {
		t.Fatalf("seed stale rejection: %v", err)
	}
	recorded.TrackID = mustTrackId(trackID)
	if err := store.Record(ctx, []core.CandidateRejectionRecord{recorded}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, trackID, clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	return keys
}

func TestPostgresRejectionStore_ActiveKeysExcludesKeysRejectedBeforeSince(t *testing.T) {
	keys := activeKeysAfterStaleThenRecord(t, "stale-source", core.CandidateRejectionRecord{SourceKey: "fresh-source", Reason: "no_match"})
	if len(keys) != 1 || keys[0] != "fresh-source" {
		t.Errorf("ActiveKeys(...) = %v, want [fresh-source]", keys)
	}
}

func TestPostgresRejectionStore_RecordRejectsEmptySourceKey(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()

	err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: insertFailedTrack(t, pool).ID, SourceKey: "", Reason: "no_match"},
	})
	if err == nil {
		t.Fatal("Record with an empty SourceKey = nil, want an error from the CHECK constraint")
	}
}

func TestPostgresRejectionStore_RecordWithCancelledContextReturnsError(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: insertFailedTrack(t, pool).ID, SourceKey: "source-a", Reason: "no_match"},
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Record with a cancelled context = %v, want an error wrapping context.Canceled", err)
	}
}

func TestPostgresRejectionStore_RecordOnClosedPoolReturnsError(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresRejectionStore(pool)
	pool.Close()

	err := store.Record(t.Context(), []core.CandidateRejectionRecord{
		{TrackID: ids.NewTrackId(), SourceKey: "source-a", Reason: "no_match"},
	})
	if err == nil {
		t.Error("Record on a closed pool = nil, want an error")
	}
}

func TestPostgresRejectionStore_ReRecordingAStaleKeyMakesItActiveAgain(t *testing.T) {
	keys := activeKeysAfterStaleThenRecord(t, "soundcloud.com/bran-van-3000/drinking-in-l-a-3", core.CandidateRejectionRecord{SourceKey: "soundcloud.com/bran-van-3000/drinking-in-l-a-3", Reason: "drm"})
	if len(keys) != 1 || keys[0] != "soundcloud.com/bran-van-3000/drinking-in-l-a-3" {
		t.Errorf("ActiveKeys(...) = %v, want [soundcloud.com/bran-van-3000/drinking-in-l-a-3] after re-recording refreshed rejected_at", keys)
	}
}

func TestPostgresRejectionStore_ActiveKeysOnlyReturnsTheRequestedTracksKeys(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackA := insertFailedTrack(t, pool).ID.String()
	trackB := insertFailedTrack(t, pool).ID.String()

	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackA), SourceKey: "shared-source", Reason: "drm"},
		{TrackID: mustTrackId(trackB), SourceKey: "shared-source", Reason: "no_match"},
		{TrackID: mustTrackId(trackB), SourceKey: "only-b-source", Reason: "no_match"},
	}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, trackA, clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	if len(keys) != 1 || keys[0] != "shared-source" {
		t.Errorf("ActiveKeys(trackA) = %v, want [shared-source]", keys)
	}
}

func TestPostgresRejectionStore_ActiveKeysForATrackWithNoRejectionsIsEmpty(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)

	keys, err := activeKeys(t.Context(), store, ids.Real().String(), downloadtest.FixedNow().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	if len(keys) != 0 {
		t.Errorf("ActiveKeys(...) = %v, want no keys", keys)
	}
}

func TestPostgresRejectionStore_SourceKeyWithQuotesAndUnicodeRoundTripsVerbatim(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()
	hostile := core.SourceKey(`https://example.com/watch?v=x'); DROP TABLE download_rejections;-- "Beyoncé" ☃`)

	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: hostile, Reason: "qualifier", Detail: `it's "live"`},
	}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, trackID, clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	if len(keys) != 1 || keys[0] != string(hostile) {
		t.Errorf("ActiveKeys(...) = %q, want [%q]", keys, hostile)
	}
}

func TestPostgresRejectionStore_ActiveKeysWithCancelledContextReturnsError(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := activeKeys(ctx, store, ids.Real().String(), downloadtest.FixedNow().Add(-30*24*time.Hour))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("ActiveKeys with a cancelled context = %v, want an error wrapping context.Canceled", err)
	}
}

func TestPostgresRejectionStore_RecordWithNoRecordsSucceeds(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)

	if err := store.Record(t.Context(), nil); err != nil {
		t.Errorf("Record(nil) = %v, want nil", err)
	}
}

func TestPostgresRejectionStore_RecordBatchWithOneInvalidRecordStoresNothing(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()

	err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "valid-source", Reason: "no_match"},
		{TrackID: mustTrackId(trackID), SourceKey: "", Reason: "no_match"},
	})
	if err == nil {
		t.Fatal("Record with an empty SourceKey in the batch = nil, want an error")
	}
	keys, err := activeKeys(ctx, store, trackID, clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	if len(keys) != 0 {
		t.Errorf("ActiveKeys(...) = %v, want none after a failed batch", keys)
	}
}

func TestPostgresRejectionStore_RecordWithDuplicateKeyInBatchKeepsLastAndStoresOthers(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()

	err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "no_match", Detail: "first pass"},
		{TrackID: mustTrackId(trackID), SourceKey: "source-b", Reason: "drm"},
		{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "checksum_mismatch", Detail: "second pass"},
	})
	if err != nil {
		t.Fatalf("Record(...) with a duplicate key in the batch = %v, want nil", err)
	}

	rows, err := pool.Query(ctx, `SELECT source_key, reason, detail FROM download_rejections WHERE track_id = $1 ORDER BY source_key`, trackID)
	if err != nil {
		t.Fatalf("query download_rejections: %v", err)
	}
	defer rows.Close()

	type row struct{ sourceKey, reason, detail string }
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.sourceKey, &r.reason, &r.detail); err != nil {
			t.Fatalf("scan download_rejections row: %v", err)
		}
		got = append(got, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate download_rejections rows: %v", err)
	}

	want := []row{
		{sourceKey: "source-a", reason: "checksum_mismatch", detail: "second pass"},
		{sourceKey: "source-b", reason: "drm", detail: ""},
	}
	if len(got) != len(want) {
		t.Fatalf("rows for track = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestPostgresRejectionStore_ConcurrentRecordsOfTheSameKeysAllSucceed(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()

	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() {
			errs <- store.Record(ctx, []core.CandidateRejectionRecord{
				{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "no_match"},
				{TrackID: mustTrackId(trackID), SourceKey: "source-b", Reason: "drm"},
			})
		}()
	}
	for i := 0; i < 8; i++ {
		if err := <-errs; err != nil {
			t.Errorf("concurrent Record(...) = %v, want nil", err)
		}
	}
	keys, err := activeKeys(ctx, store, trackID, clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	if len(keys) != 2 {
		t.Errorf("ActiveKeys(...) = %v, want two keys", keys)
	}
}

func TestPostgresRejectionStore_PruneDeletesRowsOlderThanRetentionAndKeepsNewer(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.UUID().String()

	for _, seed := range []struct {
		key string
		age string
	}{{"ancient", "61 days"}, {"inside-lookback", "45 days"}, {"fresh", "1 day"}} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO download_rejections (track_id, track_uuid, source_key, reason, rejected_at) VALUES ($1::text, $1::text::uuid, $2, 'no_match', $4::timestamptz - $3::interval)`,
			trackID, seed.key, seed.age, downloadtest.FixedNow()); err != nil {
			t.Fatalf("seed rejection %s: %v", seed.key, err)
		}
	}

	if _, err := store.Prune(ctx, downloadtest.FixedNow()); err != nil {
		t.Fatalf("Prune(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, trackID, downloadtest.FixedNow().Add(-90*24*time.Hour))
	if err != nil {
		t.Fatalf("ActiveKeys(...) = %v, want nil", err)
	}
	if len(keys) != 2 || keys[0] != "fresh" || keys[1] != "inside-lookback" {
		t.Errorf("keys after Prune = %v, want [fresh inside-lookback]", keys)
	}
}

const storePruneBatch = 1000

func TestPostgresRejectionStore_PruneRemovesMoreRowsThanOneBatch(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()
	total := storePruneBatch + 5

	if _, err := pool.Exec(ctx,
		`INSERT INTO download_rejections (track_id, track_uuid, source_key, reason, rejected_at)
		 SELECT $1::text, $1::text::uuid, 'k' || g, 'no_match', $3::timestamptz - interval '100 days' FROM generate_series(1, $2) g`,
		trackID, total, downloadtest.FixedNow()); err != nil {
		t.Fatalf("seed rejections: %v", err)
	}

	if _, err := store.Prune(ctx, downloadtest.FixedNow()); err != nil {
		t.Fatalf("Prune(...) = %v, want nil", err)
	}

	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM download_rejections WHERE track_id = $1`, trackID).Scan(&left); err != nil {
		t.Fatalf("count rejections: %v", err)
	}
	if left != 0 {
		t.Errorf("rejections left after Prune = %d, want 0", left)
	}
}

func TestPostgresRejectionStore_ARejectionJudgedWithNoLengthOrMBIDKeepsAnEmptyBasisNotNone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()

	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "unknown-length", Reason: "identity", Basis: core.RejectionBasis{}},
	}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	prior, err := store.Active(ctx, mustTrackId(trackID), clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("Active(...) = %v, want nil", err)
	}
	if len(prior) != 1 {
		t.Fatalf("Active(...) = %+v, want one rejection", prior)
	}
	if prior[0].Basis == nil || *prior[0].Basis != (core.RejectionBasis{}) {
		t.Errorf("basis = %v, want a recorded basis of 0s and no MBID, not the nil of a legacy row", prior[0].Basis)
	}
}

func TestPostgresRejectionStore_ReRecordingALegacyRowWritesItsBasis(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()
	basis := core.RejectionBasis{ExpectedSeconds: 201, ReferenceMBID: "mbid-now"}

	if _, err := pool.Exec(ctx,
		`INSERT INTO download_rejections (track_id, track_uuid, source_key, reason, rejected_at) VALUES ($1::text, $1::text::uuid, 'legacy', 'duration', now() - interval '2 days')`,
		trackID); err != nil {
		t.Fatalf("seed legacy rejection: %v", err)
	}
	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "legacy", Reason: "duration", Basis: basis},
	}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	prior, err := store.Active(ctx, mustTrackId(trackID), clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("Active(...) = %v, want nil", err)
	}
	if len(prior) != 1 || prior[0].Basis == nil || *prior[0].Basis != basis {
		t.Errorf("Active(...) = %+v, want the legacy row rewritten with basis %+v", prior, basis)
	}
}

func TestPostgresRejectionStore_ReRecordingOnANewBasisReplacesTheOldOne(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID.String()
	newer := core.RejectionBasis{ExpectedSeconds: 0, ReferenceMBID: ""}

	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "duration", Basis: core.RejectionBasis{ExpectedSeconds: 150, ReferenceMBID: "mbid-old"}},
	}); err != nil {
		t.Fatalf("first Record(...) = %v, want nil", err)
	}
	if err := store.Record(ctx, []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "fingerprint", Basis: newer},
	}); err != nil {
		t.Fatalf("second Record(...) = %v, want nil", err)
	}

	prior, err := store.Active(ctx, mustTrackId(trackID), clock.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("Active(...) = %v, want nil", err)
	}
	if len(prior) != 1 || prior[0].Basis == nil || *prior[0].Basis != newer {
		t.Errorf("Active(...) = %+v, want one row carrying the later basis %+v", prior, newer)
	}
}

func TestPostgresRejectionStore_DeletingATrackDeletesItsRejections(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	kept := insertFailedTrack(t, pool).ID.String()
	deleted := insertFailedTrack(t, pool).ID
	for _, trackID := range []string{kept, deleted.String()} {
		if err := store.Record(ctx, []core.CandidateRejectionRecord{{TrackID: mustTrackId(trackID), SourceKey: "source-a", Reason: "no_match"}}); err != nil {
			t.Fatalf("Record(...) = %v, want nil", err)
		}
	}

	if _, err := pool.Exec(ctx, `DELETE FROM tracks WHERE id = $1`, deleted.UUID()); err != nil {
		t.Fatalf("delete track: %v", err)
	}

	if got := countRejectionsOf(t, pool, deleted.String()); got != 0 {
		t.Errorf("rejections of the deleted track = %d, want none", got)
	}
	if got := countRejectionsOf(t, pool, kept); got != 1 {
		t.Errorf("rejections of the live track = %d, want 1", got)
	}
}

func TestPostgresRejectionStore_RecordForATrackThatIsGoneStoresOnlyTheLiveTracksRows(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	live := insertFailedTrack(t, pool).ID.String()
	gone := ids.Real().String()

	if err := store.Record(t.Context(), []core.CandidateRejectionRecord{
		{TrackID: mustTrackId(gone), SourceKey: "source-a", Reason: "no_match"},
		{TrackID: mustTrackId(live), SourceKey: "source-a", Reason: "no_match"},
	}); err != nil {
		t.Fatalf("Record(...) with a track that is gone = %v, want nil", err)
	}

	if got := countRejectionsOf(t, pool, gone); got != 0 {
		t.Errorf("rejections of a track that is gone = %d, want none", got)
	}
	if got := countRejectionsOf(t, pool, live); got != 1 {
		t.Errorf("rejections of the live track = %d, want 1", got)
	}
}

func TestPostgresRejectionStore_ReRecordingARowWithNoTrackLinkLinksIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID := insertFailedTrack(t, pool).ID
	if _, err := pool.Exec(ctx,
		`INSERT INTO download_rejections (track_id, source_key, reason, rejected_at) VALUES ($1, 'source-a', 'no_match', now())`,
		trackID.String()); err != nil {
		t.Fatalf("seed a rejection written before the link: %v", err)
	}

	if err := store.Record(ctx, []core.CandidateRejectionRecord{{TrackID: trackID, SourceKey: "source-a", Reason: "duration"}}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, trackID.String(), clock.Now().Add(-time.Hour))
	if err != nil || len(keys) != 1 {
		t.Errorf("Active(...) = %v, %v, want the re-recorded row found by its track", keys, err)
	}
}

func countRejectionsOf(t *testing.T, pool *pgxpool.Pool, trackID string) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM download_rejections WHERE track_id = $1`, trackID).Scan(&count); err != nil {
		t.Fatalf("count rejections: %v", err)
	}
	return count
}

func TestPostgresRejectionStore_ActiveReturnsARejectionTheOldVersionWroteWithNoTrackLink(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	trackID, other := insertFailedTrack(t, pool).ID.String(), insertFailedTrack(t, pool).ID.String()
	for _, seed := range []struct{ trackID, key, age string }{
		{trackID, "unlinked", "1 day"}, {trackID, "unlinked-expired", "45 days"}, {other, "unlinked-other", "1 day"},
	} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO download_rejections (track_id, source_key, reason, rejected_at) VALUES ($1, $2, 'no_match', now() - $3::interval)`,
			seed.trackID, seed.key, seed.age); err != nil {
			t.Fatalf("seed rejection %s: %v", seed.key, err)
		}
	}
	if err := store.Record(ctx, []core.CandidateRejectionRecord{{TrackID: mustTrackId(trackID), SourceKey: "linked", Reason: "no_match"}}); err != nil {
		t.Fatalf("Record(...) = %v, want nil", err)
	}

	keys, err := activeKeys(ctx, store, trackID, clock.Now().Add(-30*24*time.Hour))

	if err != nil || !slices.Equal(keys, []string{"linked", "unlinked"}) {
		t.Errorf("Active(...) = %v, %v, want [linked unlinked]", keys, err)
	}
}

func TestPostgresRejectionStore_PruneRemovesUnlinkedRowsWhoseTrackIsGoneInMoreThanOneBatch(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresRejectionStore(pool)
	ctx := t.Context()
	live, gone := insertFailedTrack(t, pool).ID.String(), ids.Real().String()
	for _, trackID := range []string{live, gone} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO download_rejections (track_id, source_key, reason) SELECT $1, 'k' || g, 'no_match' FROM generate_series(1, $2) g`,
			trackID, storePruneBatch+5); err != nil {
			t.Fatalf("seed unlinked rejections: %v", err)
		}
	}

	if _, err := store.Prune(ctx, downloadtest.FixedNow()); err != nil {
		t.Fatalf("Prune(...) = %v, want nil", err)
	}

	if left := countRejectionsOf(t, pool, gone); left != 0 {
		t.Errorf("unlinked rejections of the track that is gone = %d, want none", left)
	}
	if left := countRejectionsOf(t, pool, live); left != storePruneBatch+5 {
		t.Errorf("unlinked rejections of the live track = %d, want all %d", left, storePruneBatch+5)
	}
}
