package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	sharedids "altune/api/shared/ids"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	lastMigrationBeforeTheUpgradeColumns = "095_download_rejections_drop_track_uuid_index.sql"
	upgradeColumnsTrigger                = "download_upgrade_state_columns_from_evidence"
	rowsPastOneBackfillBatch             = 1500
	floatNeedingEveryDigit               = 0.30000000000000004
)

var upgradeColumnsMigrations = []string{
	"096_download_upgrade_state_progress_columns.sql",
	"097_download_upgrade_state_columns_from_evidence.sql",
	"098_download_upgrade_state_columns_backfill.sql",
}

func poolWithUpgradeColumns(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return dbtest.PoolMigratedThrough(t, upgradeColumnsMigrations[len(upgradeColumnsMigrations)-1])
}

type oldReleaseProgress struct {
	TriedAt                 time.Time `json:"upgrade_tried_at"`
	Tries                   int       `json:"upgrade_tries"`
	LastOutcome             string    `json:"upgrade_last_outcome"`
	BestAvailableGeneration int       `json:"best_available_generation"`
	BestAvailableReason     string    `json:"best_available_reason"`
	BestAvailableAt         time.Time `json:"best_available_at"`
	InPlaceGeneration       int       `json:"in_place_generation"`
	InPlaceAt               time.Time `json:"in_place_at"`
	InPlaceBasis            string    `json:"in_place_basis"`
	InPlaceBitErrorRate     float64   `json:"in_place_bit_error_rate"`
	InPlaceFailures         int       `json:"in_place_failures"`
}

func storedUpgradeProgress(progress core.UpgradeProgress) string {
	stored := map[string]any{"in_place_generation": progress.InPlaceGeneration}
	if progress.Tries != 0 {
		stored["upgrade_tries"] = progress.Tries
	}
	if !progress.TriedAt.IsZero() {
		stored["upgrade_tried_at"] = progress.TriedAt
	}
	if progress.LastOutcome != "" {
		stored["upgrade_last_outcome"] = progress.LastOutcome
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		panic(fmt.Sprintf("encode the stored upgrade progress: %v", err))
	}
	return string(raw)
}

const readProgressColumnsSQL = `
SELECT evidence, upgrade_tried_at, COALESCE(upgrade_tries, 0), COALESCE(upgrade_last_outcome, ''),
	COALESCE(best_available_generation, 0), COALESCE(best_available_reason, ''), best_available_at,
	COALESCE(in_place_generation, 0), in_place_at, COALESCE(in_place_basis, ''),
	COALESCE(in_place_bit_error_rate, 0), COALESCE(in_place_failures, 0),
	num_nonnulls(upgrade_tried_at, upgrade_tries, upgrade_last_outcome, best_available_generation, best_available_reason,
		best_available_at, in_place_generation, in_place_at, in_place_basis, in_place_bit_error_rate, in_place_failures),
	(SELECT count(*) FROM jsonb_each(evidence) WHERE jsonb_typeof(value) <> 'null')
FROM download_upgrade_state WHERE track_id = $1`

func progressColumnsAgreeWithJSON(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) core.UpgradeProgress {
	t.Helper()
	var stored []byte
	var columns core.UpgradeProgress
	var triedAt, bestAvailableAt, inPlaceAt *time.Time
	var columnsSet, keysSet int
	if err := pool.QueryRow(t.Context(), readProgressColumnsSQL, id.UUID()).Scan(&stored, &triedAt, &columns.Tries, &columns.LastOutcome,
		&columns.BestAvailableGeneration, &columns.BestAvailableReason, &bestAvailableAt,
		&columns.InPlaceGeneration, &inPlaceAt, &columns.InPlaceBasis,
		&columns.InPlaceBitErrorRate, &columns.InPlaceFailures, &columnsSet, &keysSet); err != nil {
		t.Fatalf("read the progress columns: %v", err)
	}
	columns.TriedAt, columns.BestAvailableAt, columns.InPlaceAt = timeOrZero(triedAt), timeOrZero(bestAvailableAt), timeOrZero(inPlaceAt)
	var fromJSON oldReleaseProgress
	if err := json.Unmarshal(stored, &fromJSON); err != nil {
		t.Fatalf("the old release cannot read the stored JSON %s: %v", stored, err)
	}
	if !sameUpgradeProgress(columns, core.UpgradeProgress(fromJSON)) {
		t.Errorf("columns %+v disagree with the JSON %s", columns, stored)
	}
	if columnsSet != keysSet {
		t.Errorf("%d columns are set but the JSON %s holds %d keys", columnsSet, stored, keysSet)
	}
	return columns
}

func timeOrZero(at *time.Time) time.Time {
	if at == nil {
		return time.Time{}
	}
	return *at
}

func sameUpgradeProgress(got, want core.UpgradeProgress) bool {
	times := [][2]time.Time{{got.TriedAt, want.TriedAt}, {got.BestAvailableAt, want.BestAvailableAt}, {got.InPlaceAt, want.InPlaceAt}}
	for _, pair := range times {
		if !pair[0].Equal(pair[1]) {
			return false
		}
	}
	got.TriedAt, got.BestAvailableAt, got.InPlaceAt = want.TriedAt, want.BestAvailableAt, want.InPlaceAt
	return got == want
}

type storedShape struct {
	name, stored string
	want         core.UpgradeProgress
}

func storedUpgradeShapes() []storedShape {
	triedAt := time.Date(2026, 12, 2, 8, 15, 30, 123_456_000, time.UTC)
	inPlaceAt := time.Date(2026, 12, 1, 9, 0, 0, 123_456_000, time.UTC)
	bestAt := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	failedAt := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	return []storedShape{
		{"an empty object", `{}`, core.UpgradeProgress{}},
		{
			"checked in place", `{"in_place_at": "2026-12-01T09:00:00.123456+00:00", "in_place_basis": "acoustid", "in_place_generation": 3, "in_place_bit_error_rate": 0.06}`,
			core.UpgradeProgress{InPlaceAt: inPlaceAt, InPlaceBasis: "acoustid", InPlaceGeneration: 3, InPlaceBitErrorRate: 0.06},
		},
		{
			"checked in place with no basis and no rate", `{"in_place_at": "2026-12-01T09:00:00.123456+00:00", "in_place_generation": 1}`,
			core.UpgradeProgress{InPlaceAt: inPlaceAt, InPlaceGeneration: 1},
		},
		{
			"tried with an outcome", `{"upgrade_tries": 2, "upgrade_tried_at": "2026-12-02T08:15:30.123456+00:00", "upgrade_last_outcome": "no_better_source"}`,
			core.UpgradeProgress{Tries: 2, TriedAt: triedAt, LastOutcome: "no_better_source"},
		},
		{
			"tried before outcomes were kept", `{"upgrade_tries": 1, "upgrade_tried_at": "2026-12-02T08:15:30.123456+00:00"}`,
			core.UpgradeProgress{Tries: 1, TriedAt: triedAt},
		},
		{
			"given up as best available", `{"upgrade_tries": 0, "best_available_at": "2026-12-03T00:00:00+00:00", "best_available_reason": "no source graded above D after 3 tries", "best_available_generation": 3}`,
			core.UpgradeProgress{BestAvailableAt: bestAt, BestAvailableReason: "no source graded above D after 3 tries", BestAvailableGeneration: 3},
		},
		{
			"failing in place", `{"upgrade_tried_at": "2026-12-04T00:00:00+00:00", "in_place_failures": 2}`,
			core.UpgradeProgress{TriedAt: failedAt, InPlaceFailures: 2},
		},
		{
			"every key", `{"upgrade_tries": 2, "upgrade_tried_at": "2026-12-02T08:15:30.123456+00:00", "upgrade_last_outcome": "kept_current", "best_available_generation": 3, "best_available_reason": "nothing better", "best_available_at": "2026-12-03T00:00:00+00:00", "in_place_generation": 3, "in_place_at": "2026-12-01T09:00:00.123456+00:00", "in_place_basis": "acoustid", "in_place_bit_error_rate": 0.06, "in_place_failures": 1}`,
			core.UpgradeProgress{
				Tries: 2, TriedAt: triedAt, LastOutcome: "kept_current", BestAvailableGeneration: 3, BestAvailableReason: "nothing better", BestAvailableAt: bestAt,
				InPlaceGeneration: 3, InPlaceAt: inPlaceAt, InPlaceBasis: "acoustid", InPlaceBitErrorRate: 0.06, InPlaceFailures: 1,
			},
		},
		{"keys that are JSON null", `{"upgrade_tries": null, "upgrade_tried_at": null, "in_place_generation": null, "in_place_bit_error_rate": null, "in_place_basis": null}`, core.UpgradeProgress{}},
		{"a time written in another offset", `{"upgrade_tried_at": "2026-12-02T03:15:30.123456-05:00", "upgrade_tries": 1}`, core.UpgradeProgress{TriedAt: triedAt, Tries: 1}},
		{"a rate that needs every digit of a float", `{"in_place_generation": 2, "in_place_bit_error_rate": 0.30000000000000004}`, core.UpgradeProgress{InPlaceGeneration: 2, InPlaceBitErrorRate: floatNeedingEveryDigit}},
	}
}

func insertStoredState(t *testing.T, pool *pgxpool.Pool, stored string) sharedids.TrackId {
	t.Helper()
	return insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), state: stored, sourceURL: sourceURL("shape")})
}

func TestUpgradeStateColumns_TheBackfillFillsTheColumnsOfEveryStoredShape(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheUpgradeColumns)
	shapes := storedUpgradeShapes()
	seeded := make([]sharedids.TrackId, len(shapes))
	for i, shape := range shapes {
		seeded[i] = insertStoredState(t, pool, shape.stored)
	}
	seedTriedStates(t, pool, rowsPastOneBackfillBatch)

	for _, migration := range upgradeColumnsMigrations {
		dbtest.RunMigration(t, pool, migration)
	}

	for i, shape := range shapes {
		t.Run(shape.name, func(t *testing.T) {
			if got := progressColumnsAgreeWithJSON(t, pool, seeded[i]); !sameUpgradeProgress(got, shape.want) {
				t.Errorf("columns = %+v, want %+v", got, shape.want)
			}
		})
	}
	var filled int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM download_upgrade_state WHERE upgrade_tries = 5 AND upgrade_tried_at IS NOT NULL`).Scan(&filled); err != nil {
		t.Fatalf("count the filled rows: %v", err)
	}
	if want := rowsPastOneBackfillBatch; filled != want {
		t.Errorf("%d rows hold their tries in columns, want %d: every batch is filled", filled, want)
	}
}

func seedTriedStates(t *testing.T, pool *pgxpool.Pool, rows int) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `
		WITH seeded AS (
			INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status)
			SELECT gen_random_uuid(), gen_random_uuid(), 'Seeded', 'Artist', 'Album', 'seeded-' || g, 'ready'
			FROM generate_series(1, $1) g
			RETURNING id)
		INSERT INTO download_upgrade_state (track_id, evidence)
		SELECT id, '{"upgrade_tries": 5, "upgrade_tried_at": "2026-12-02T08:15:30+00:00"}'::jsonb FROM seeded`, rows); err != nil {
		t.Fatalf("seed %d tried states: %v", rows, err)
	}
}

func TestUpgradeStateColumns_TheTriggerFillsTheColumnsOfEveryStoredShapeWrittenAsJSON(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := poolWithUpgradeColumns(t)
	every := storedUpgradeShapes()[7].stored

	for _, shape := range storedUpgradeShapes() {
		t.Run("inserted "+shape.name, func(t *testing.T) {
			id := insertStoredState(t, pool, shape.stored)
			if got := progressColumnsAgreeWithJSON(t, pool, id); !sameUpgradeProgress(got, shape.want) {
				t.Errorf("columns = %+v, want %+v", got, shape.want)
			}
		})
		t.Run("every key updated to "+shape.name, func(t *testing.T) {
			id := insertStoredState(t, pool, every)
			if _, err := pool.Exec(t.Context(), `UPDATE download_upgrade_state SET evidence = $2::jsonb WHERE track_id = $1`, id.UUID(), shape.stored); err != nil {
				t.Fatalf("update the JSON: %v", err)
			}
			if got := progressColumnsAgreeWithJSON(t, pool, id); !sameUpgradeProgress(got, shape.want) {
				t.Errorf("columns = %+v, want %+v: a key the JSON lost must leave its column empty", got, shape.want)
			}
		})
	}
}

func TestUpgradeStateColumns_ACorruptProgressIsRefusedWhenWrittenSoItNeverReadsAsNeverTried(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := poolWithUpgradeColumns(t)
	cases := map[string]string{
		"tries is not a number":           `{"upgrade_tried_at": "2026-01-10T12:00:00Z", "upgrade_tries": "two"}`,
		"a generation that is a fraction": `{"in_place_generation": 2.5}`,
		"a time that is no time":          `{"upgrade_tried_at": "yesterday"}`,
		"a rate that is text":             `{"in_place_bit_error_rate": "low"}`,
	}
	for name, stored := range cases {
		t.Run(name, func(t *testing.T) {
			id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), sourceURL: sourceURL("corrupt")})
			if _, err := pool.Exec(t.Context(), `INSERT INTO download_upgrade_state (track_id, evidence) VALUES ($1, $2::jsonb)`, id.UUID(), stored); err == nil {
				t.Errorf("writing %s = nil, want the database to refuse it", stored)
			}
		})
	}
}

const (
	oldReleaseNoteAttemptSQL = `
INSERT INTO download_upgrade_state AS s (track_id, evidence, rejected_source_keys)
SELECT t.id,
	jsonb_build_object('upgrade_tried_at', now(), 'upgrade_tries', $3::int, 'upgrade_last_outcome', $5::text),
	CASE WHEN $2::text = '' THEN '{}'::text[] ELSE ARRAY[$2::text] END
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	evidence = s.evidence || jsonb_build_object(
		'upgrade_tried_at', now(),
		'upgrade_tries', COALESCE((s.evidence->>'upgrade_tries')::int, 0) + $3::int,
		'upgrade_last_outcome', $5::text),
	rejected_source_keys = CASE
		WHEN $2::text = '' OR $2::text = ANY(s.rejected_source_keys) THEN s.rejected_source_keys
		ELSE (array_append(s.rejected_source_keys, $2::text))[
			greatest(cardinality(s.rejected_source_keys) + 2 - $4::int, 1):]
	END
RETURNING (evidence->>'upgrade_tries')::int`

	oldReleaseGiveUpSQL = `
INSERT INTO download_upgrade_state AS s (track_id, evidence)
SELECT t.id, jsonb_build_object(
		'best_available_generation', $2::int,
		'best_available_reason', $3::text,
		'best_available_at', now(),
		'upgrade_tries', 0)
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	evidence = s.evidence || EXCLUDED.evidence`

	oldReleaseRecordInPlaceSQL = `
INSERT INTO download_upgrade_state AS s (track_id, evidence)
SELECT t.id, jsonb_strip_nulls(jsonb_build_object(
		'in_place_generation', $2::int,
		'in_place_at', now(),
		'in_place_basis', NULLIF($3::text, ''),
		'in_place_bit_error_rate', NULLIF($4::float8, 0)))
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	evidence = (s.evidence - 'in_place_failures') || EXCLUDED.evidence`

	oldReleaseNoteInPlaceErrorSQL = `
INSERT INTO download_upgrade_state AS s (track_id, evidence)
SELECT t.id, jsonb_build_object('upgrade_tried_at', now(), 'in_place_failures', 1)
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	evidence = s.evidence || jsonb_build_object(
		'upgrade_tried_at', now(),
		'in_place_failures', COALESCE((s.evidence->>'in_place_failures')::int, 0) + 1)
RETURNING (evidence->>'in_place_failures')::int`

	oldReleaseEnsureSQL = `
INSERT INTO download_upgrade_state (track_id) SELECT id FROM library_track_acquisition WHERE id = $1 ON CONFLICT (track_id) DO NOTHING`

	oldReleaseSettleSQL = `
UPDATE download_upgrade_state
SET rejected_source_keys = $2,
	evidence = CASE WHEN $3::boolean THEN '{}'::jsonb ELSE evidence END
WHERE track_id = $1`
)

func TestUpgradeStateColumns_TheOldReleasesWritesStillLandAndFillTheColumns(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := poolWithUpgradeColumns(t)
	ctx := t.Context()
	id := insertUpgradableTrack(ctx, t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), sourceURL: sourceURL("old-release")})
	steps := []struct {
		name  string
		write func() error
		want  func(core.UpgradeProgress) bool
	}{
		{"ensure the row", func() error {
			_, err := pool.Exec(ctx, oldReleaseEnsureSQL, id.UUID())
			return errtest.Surface(err)
		}, func(p core.UpgradeProgress) bool { return p == core.UpgradeProgress{} }},
		{"note a counted attempt", func() error {
			return pool.QueryRow(ctx, oldReleaseNoteAttemptSQL, id.UUID(), "yt:a", 1, core.MaxRejectedSourceKeys, "no_better_source").Scan(new(int))
		}, func(p core.UpgradeProgress) bool {
			return p.Tries == 1 && !p.TriedAt.IsZero() && p.LastOutcome == "no_better_source"
		}},
		{"note another counted attempt", func() error {
			return pool.QueryRow(ctx, oldReleaseNoteAttemptSQL, id.UUID(), "", 1, core.MaxRejectedSourceKeys, "kept_current").Scan(new(int))
		}, func(p core.UpgradeProgress) bool { return p.Tries == 2 && p.LastOutcome == "kept_current" }},
		{"give up", func() error {
			_, err := pool.Exec(ctx, oldReleaseGiveUpSQL, id.UUID(), 3, "nothing better")
			return errtest.Surface(err)
		}, func(p core.UpgradeProgress) bool {
			return p.Tries == 0 && p.BestAvailableGeneration == 3 && p.BestAvailableReason == "nothing better" && !p.BestAvailableAt.IsZero()
		}},
		{
			"note an in-place failure", func() error { return pool.QueryRow(ctx, oldReleaseNoteInPlaceErrorSQL, id.UUID()).Scan(new(int)) },
			func(p core.UpgradeProgress) bool { return p.InPlaceFailures == 1 },
		},
		{"record the in-place state", func() error {
			_, err := pool.Exec(ctx, oldReleaseRecordInPlaceSQL, id.UUID(), 2, "acoustid", floatNeedingEveryDigit)
			return errtest.Surface(err)
		}, func(p core.UpgradeProgress) bool {
			return p.InPlaceFailures == 0 && p.InPlaceGeneration == 2 && p.InPlaceBasis == "acoustid" && p.InPlaceBitErrorRate == floatNeedingEveryDigit
		}},
		{"settle and keep the progress", func() error {
			_, err := pool.Exec(ctx, oldReleaseSettleSQL, id.UUID(), []string{"yt:a"}, false)
			return errtest.Surface(err)
		}, func(p core.UpgradeProgress) bool { return p.InPlaceGeneration == 2 && p.BestAvailableGeneration == 3 }},
		{"settle and reset the progress", func() error {
			_, err := pool.Exec(ctx, oldReleaseSettleSQL, id.UUID(), []string{"yt:a"}, true)
			return errtest.Surface(err)
		}, func(p core.UpgradeProgress) bool { return p == core.UpgradeProgress{} }},
	}
	for _, step := range steps {
		if err := step.write(); err != nil {
			t.Fatalf("the old release's %s = %v, want nil", step.name, err)
		}
		if got := progressColumnsAgreeWithJSON(t, pool, id); !step.want(got) {
			t.Errorf("after the old release's %s the columns hold %+v", step.name, got)
		}
	}
}

type progressWrite struct {
	name  string
	write func(context.Context, *persistence.PostgresUpgradeStore, sharedids.TrackId) error
}

func progressWrites() []progressWrite {
	settle := func(evidence core.EvidenceFate, keys ...core.SourceKey) func(context.Context, *persistence.PostgresUpgradeStore, sharedids.TrackId) error {
		return func(ctx context.Context, store *persistence.PostgresUpgradeStore, id sharedids.TrackId) error {
			return store.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: keys, Evidence: evidence})
		}
	}
	inPlace := func(record core.InPlaceRecord) func(context.Context, *persistence.PostgresUpgradeStore, sharedids.TrackId) error {
		return func(ctx context.Context, store *persistence.PostgresUpgradeStore, id sharedids.TrackId) error {
			return store.RecordInPlaceState(ctx, id, record)
		}
	}
	attempt := func(noted core.UpgradeAttempt) func(context.Context, *persistence.PostgresUpgradeStore, sharedids.TrackId) error {
		return func(ctx context.Context, store *persistence.PostgresUpgradeStore, id sharedids.TrackId) error {
			_, err := store.NoteAttempt(ctx, id, noted)
			return errtest.Surface(err)
		}
	}
	return []progressWrite{
		{"note a counted attempt", attempt(core.UpgradeAttempt{RejectedSourceKey: "yt:a", CountsAsTry: true, Outcome: "no_better_source"})},
		{"note an attempt that does not count", attempt(core.UpgradeAttempt{Outcome: "failed"})},
		{"give up", func(ctx context.Context, store *persistence.PostgresUpgradeStore, id sharedids.TrackId) error {
			return store.GiveUp(ctx, id, 3, "nothing better")
		}},
		{"note an in-place failure", func(ctx context.Context, store *persistence.PostgresUpgradeStore, id sharedids.TrackId) error {
			_, err := store.NoteInPlaceError(ctx, id)
			return errtest.Surface(err)
		}},
		{"record the in-place state with a basis and a rate", inPlace(core.InPlaceRecord{Generation: 2, Basis: "acoustid", BitErrorRate: floatNeedingEveryDigit})},
		{"record the in-place state with no basis and no rate", inPlace(core.InPlaceRecord{Generation: 3})},
		{"settle and keep the progress", settle(core.KeepEvidence, "yt:b")},
		{"settle and reset the progress", settle(core.ResetEvidence)},
	}
}

func writeAndCompare(t *testing.T, pool *pgxpool.Pool, write progressWrite, id sharedids.TrackId) {
	t.Helper()
	store := persistence.NewPostgresUpgradeStore(pool)
	if err := write.write(t.Context(), store, id); err != nil {
		t.Fatalf("%s = %v", write.name, err)
	}
	assertStateReadsTheColumns(t, store, id, progressColumnsAgreeWithJSON(t, pool, id))
}

func TestPostgresUpgradeStore_WritesTheColumnsAndAJSONThatAgreesWithThemWithOrWithoutTheTrigger(t *testing.T) {
	dbtest.RequireIntegration(t)
	for _, trigger := range []string{"ENABLE", "DISABLE"} {
		t.Run(trigger+" the trigger", func(t *testing.T) {
			pool := poolWithUpgradeColumns(t)
			if _, err := pool.Exec(t.Context(), `ALTER TABLE download_upgrade_state `+trigger+` TRIGGER `+upgradeColumnsTrigger); err != nil {
				t.Fatalf("%s the trigger: %v", trigger, err)
			}
			sequence := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), sourceURL: sourceURL("sequence")})
			for _, write := range progressWrites() {
				t.Run(write.name+" on a track with no state", func(t *testing.T) {
					id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("first")})
					assertNoUpgradeStateRow(t, pool, id)
					writeAndCompare(t, pool, write, id)
					writeAndCompare(t, pool, write, id)
				})
				t.Run(write.name+" after every earlier write", func(t *testing.T) {
					writeAndCompare(t, pool, write, sequence)
				})
			}
		})
	}
}

const (
	refuseTheJSONRebuildSQL = `
CREATE FUNCTION refuse_the_json_rebuild() RETURNS trigger AS $$
BEGIN
	RAISE EXCEPTION 'the JSON rebuild is refused';
END
$$ LANGUAGE plpgsql;
CREATE TRIGGER refuse_the_json_rebuild BEFORE UPDATE OF evidence ON download_upgrade_state
	FOR EACH ROW EXECUTE FUNCTION refuse_the_json_rebuild()`
	upgradeStateRowSQL    = `SELECT COALESCE((SELECT row_to_json(s)::text FROM download_upgrade_state s WHERE track_id = $1), '')`
	settleWithoutProgress = "settle and keep the progress"
)

func upgradeStateRow(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) string {
	t.Helper()
	var row string
	if err := pool.QueryRow(t.Context(), upgradeStateRowSQL, id.UUID()).Scan(&row); err != nil {
		t.Fatalf("read the upgrade state row: %v", err)
	}
	return row
}

func TestPostgresUpgradeStore_AProgressWriteWhoseJSONRebuildFailsLeavesTheRowAsItWas(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := poolWithUpgradeColumns(t)
	store := persistence.NewPostgresUpgradeStore(pool)
	written := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), sourceURL: sourceURL("written")})
	if err := store.GiveUp(t.Context(), written, 2, "nothing better"); err != nil {
		t.Fatalf("give up before the rebuild is refused: %v", err)
	}
	if _, err := pool.Exec(t.Context(), refuseTheJSONRebuildSQL); err != nil {
		t.Fatalf("refuse the JSON rebuild: %v", err)
	}
	for _, write := range progressWrites() {
		if write.name == settleWithoutProgress {
			continue
		}
		for name, id := range map[string]sharedids.TrackId{
			"on a track with no state": insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("unwritten")}),
			"on a track with progress": written,
		} {
			t.Run(write.name+" "+name, func(t *testing.T) {
				before := upgradeStateRow(t, pool, id)

				err := write.write(t.Context(), store, id)

				if err == nil {
					t.Fatalf("%s = nil, want the refused JSON rebuild to fail the write", write.name)
				}
				if after := upgradeStateRow(t, pool, id); after != before {
					t.Errorf("row = %s, want it as it was, %s: the column write must roll back with the JSON", after, before)
				}
			})
		}
	}
}

func assertNoUpgradeStateRow(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) {
	t.Helper()
	var rows int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM download_upgrade_state WHERE track_id = $1`, id.UUID()).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("upgrade state rows = %d, %v, want none so the write takes its insert path", rows, err)
	}
}

func assertStateReadsTheColumns(t *testing.T, store *persistence.PostgresUpgradeStore, id sharedids.TrackId, columns core.UpgradeProgress) {
	t.Helper()
	state, err := store.State(t.Context(), id)
	if err != nil || !sameUpgradeProgress(state.Progress, columns) {
		t.Errorf("State = %+v, %v, want the progress the columns hold, %+v", state.Progress, err, columns)
	}
}

const oldReleaseUpgradeCandidatesSQL = `
SELECT t.id, t.user_id, COALESCE(t.grade, $9::text)
FROM library_track_acquisition t
LEFT JOIN download_upgrade_state s ON s.track_id = t.id
LEFT JOIN download_jobs j ON j.track_id = t.id
WHERE t.acquisition_status = ANY($8::text[])
	AND t.has_audio
	AND (t.has_source_url OR ($5::boolean AND COALESCE((s.evidence->>'in_place_generation')::int, 0) < $2))
	AND j.available_at IS NULL
	AND COALESCE(t.grade, $9::text) <> ALL($10::text[])
	AND (
		COALESCE(t.grade, $9::text) <> $11::text
		OR ($5::boolean AND COALESCE((s.evidence->>'in_place_generation')::int, 0) < $2)
		OR ($6::int > 0 AND (
			t.source_format_id = $12::text
			OR COALESCE(t.source_kbps, 0) BETWEEN 1 AND $6::int - 1))
	)
	AND COALESCE((s.evidence->>'best_available_generation')::int, 0) < $2
	AND COALESCE((s.evidence->>'upgrade_tried_at')::timestamptz, '-infinity') < now() - make_interval(secs => $3)
	AND (
		SELECT count(*) FROM download_jobs q
		WHERE q.job_kind = 'upgrade' AND q.available_at IS NOT NULL
	) < $4
ORDER BY array_position($7::text[], COALESCE(t.grade, $9::text)) ASC NULLS FIRST,
	(s.evidence->>'upgrade_tried_at')::timestamptz ASC NULLS FIRST,
	t.id
LIMIT $1`

func gradeNames(grades []core.Grade) []string {
	names := make([]string, len(grades))
	for i, g := range grades {
		names[i] = string(g)
	}
	return names
}

func oldReleaseCandidates(t *testing.T, pool *pgxpool.Pool, selection core.UpgradeSelection) []core.UpgradeCandidate {
	t.Helper()
	rows, err := pool.Query(t.Context(), oldReleaseUpgradeCandidatesSQL,
		selection.Limit, selection.Generation, selection.RetryAfter.Seconds(), selection.MaxQueued, selection.CheckInPlace,
		selection.LowBitrateFloorKbps, gradeNames(core.WorstFirst()),
		core.StatusWires(selection.Upgradable), string(core.Ungraded), gradeNames(core.SettledGrades()), string(core.GradeA), core.LowBitrateSourceFormatID)
	if err != nil {
		t.Fatalf("the old release's candidates: %v", err)
	}
	defer rows.Close()
	var candidates []core.UpgradeCandidate
	for rows.Next() {
		var trackID, userID uuid.UUID
		var grade string
		if err := rows.Scan(&trackID, &userID, &grade); err != nil {
			t.Fatalf("scan the old release's candidate: %v", err)
		}
		candidates = append(candidates, core.UpgradeCandidate{TrackID: sharedids.TrackIdFromUUID(trackID), UserID: sharedids.NewUserId(userID), Grade: grade})
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read the old release's candidates: %v", err)
	}
	return candidates
}

func seedEveryCandidateShape(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	now := clock.Now().UTC()
	at := func(ago time.Duration) string { return now.Add(-ago).Format(time.RFC3339Nano) }
	states := []string{
		"",
		`{}`,
		`{"in_place_generation": 1, "in_place_at": "` + at(72*time.Hour) + `"}`,
		fmt.Sprintf(`{"in_place_generation": %d, "in_place_at": %q, "in_place_basis": "acoustid"}`, core.PipelineGeneration, at(72*time.Hour)),
		`{"upgrade_tries": 1, "upgrade_tried_at": "` + at(48*time.Hour) + `", "upgrade_last_outcome": "failed"}`,
		`{"upgrade_tries": 2, "upgrade_tried_at": "` + at(30*time.Hour) + `"}`,
		`{"upgrade_tries": 1, "upgrade_tried_at": "` + at(10*time.Minute) + `"}`,
		`{"upgrade_tries": 0, "best_available_generation": 1, "best_available_reason": "old", "best_available_at": "` + at(96*time.Hour) + `"}`,
		fmt.Sprintf(`{"upgrade_tries": 0, "best_available_generation": %d, "best_available_reason": "now", "best_available_at": %q}`, core.PipelineGeneration, at(time.Hour)),
		`{"upgrade_tried_at": "` + at(26*time.Hour) + `", "in_place_failures": 2}`,
	}
	trackEvidence := []string{
		"",
		evidenceOf(core.GradeF), evidenceOf(core.GradeD), evidenceOf(core.GradeC), evidenceOf(core.GradeB), evidenceOf(core.GradeA),
		evidenceOf(core.GradeAUser), evidenceOf(core.BestAvailable),
		lowBitrateEvidence(core.SourceFormat{ID: core.LowBitrateSourceFormatID, Kbps: 96}),
		lowBitrateEvidence(core.SourceFormat{ID: "140", Kbps: 64}),
	}
	for i, track := range trackEvidence {
		for j, state := range states {
			for _, url := range []*string{sourceURL(fmt.Sprintf("s%d-%d", i, j)), nil} {
				id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: track, sourceURL: url})
				if track == "" || state == "" {
					continue
				}
				if _, err := pool.Exec(t.Context(), `INSERT INTO download_upgrade_state (track_id, evidence) VALUES ($1, $2::jsonb)
					ON CONFLICT (track_id) DO UPDATE SET evidence = EXCLUDED.evidence`, id.UUID(), state); err != nil {
					t.Fatalf("store the upgrade state: %v", err)
				}
			}
		}
	}
}

func candidateSelections() []core.UpgradeSelection {
	var selections []core.UpgradeSelection
	for _, checkInPlace := range []bool{false, true} {
		for _, floor := range []int{0, 112} {
			for _, limit := range []int{1, 1000} {
				selections = append(selections, core.UpgradeSelection{
					Limit: limit, Generation: core.PipelineGeneration, RetryAfter: 24 * time.Hour, MaxQueued: 10,
					CheckInPlace: checkInPlace, LowBitrateFloorKbps: floor, Upgradable: contracttest.Rules{}.Upgradable(),
				})
			}
		}
	}
	return selections
}

func TestPostgresUpgradeStore_PicksTheSameCandidatesInTheSameOrderAsTheOldReleaseOnEveryStoredShape(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := poolWithUpgradeColumns(t)
	seedEveryCandidateShape(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	for _, selection := range candidateSelections() {
		t.Run(fmt.Sprintf("in place %v, floor %d, limit %d", selection.CheckInPlace, selection.LowBitrateFloorKbps, selection.Limit), func(t *testing.T) {
			want := oldReleaseCandidates(t, pool, selection)
			got, err := store.Candidates(t.Context(), selection)
			if err != nil {
				t.Fatalf("Candidates = %v", err)
			}
			if selection.Limit > 1 && len(want) < 20 {
				t.Fatalf("the old release picks only %d candidates: the seeded shapes cover too little", len(want))
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("candidates differ from the old release's\n got %v\nwant %v", got, want)
			}
		})
	}
}
