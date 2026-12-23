package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"context"
	"encoding/json"
	"testing"
	"time"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	lastMigrationBeforeTheUpgradeColumns = "095_download_rejections_drop_track_uuid_index.sql"
	rowsPastOneBackfillBatch             = 1500
	floatNeedingEveryDigit               = 0.30000000000000004
)

var upgradeColumnsMigrations = []string{
	"096_download_upgrade_state_progress_columns.sql",
	"097_download_upgrade_state_columns_from_evidence.sql",
	"098_download_upgrade_state_columns_backfill.sql",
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
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("shape")})
	if _, err := pool.Exec(t.Context(), `INSERT INTO download_upgrade_state (track_id, evidence) VALUES ($1, $2::jsonb)`, id.UUID(), stored); err != nil {
		t.Fatalf("store the JSON upgrade state: %v", err)
	}
	return id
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

const (
	oldColourReadUpgradeStateSQL = `
SELECT rejected_source_keys, upgrade_tried_at, COALESCE(upgrade_tries, 0), COALESCE(upgrade_last_outcome, ''),
	COALESCE(best_available_generation, 0), COALESCE(best_available_reason, ''), best_available_at,
	COALESCE(in_place_generation, 0), in_place_at, COALESCE(in_place_basis, ''),
	COALESCE(in_place_bit_error_rate, 0), COALESCE(in_place_failures, 0)
FROM download_upgrade_state WHERE track_id = $1`

	oldColourWriteProgressJSONSQL = `
UPDATE download_upgrade_state SET evidence = jsonb_strip_nulls(jsonb_build_object(
	'upgrade_tried_at', upgrade_tried_at,
	'upgrade_tries', upgrade_tries,
	'upgrade_last_outcome', upgrade_last_outcome,
	'best_available_generation', best_available_generation,
	'best_available_reason', best_available_reason,
	'best_available_at', best_available_at,
	'in_place_generation', in_place_generation,
	'in_place_at', in_place_at,
	'in_place_basis', in_place_basis,
	'in_place_bit_error_rate', in_place_bit_error_rate,
	'in_place_failures', in_place_failures))
WHERE track_id = $1`

	staleOldReleaseJSON = `{"upgrade_tries": 7, "in_place_generation": 9}`
)

func oldColourReads(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) core.UpgradeProgress {
	t.Helper()
	var keys []core.SourceKey
	var p core.UpgradeProgress
	var triedAt, bestAvailableAt, inPlaceAt *time.Time
	if err := pool.QueryRow(t.Context(), oldColourReadUpgradeStateSQL, id.UUID()).Scan(&keys,
		&triedAt, &p.Tries, &p.LastOutcome, &p.BestAvailableGeneration, &p.BestAvailableReason, &bestAvailableAt,
		&p.InPlaceGeneration, &inPlaceAt, &p.InPlaceBasis, &p.InPlaceBitErrorRate, &p.InPlaceFailures); err != nil {
		t.Fatalf("bffb8913e's read of the upgrade state: %v", err)
	}
	p.TriedAt, p.BestAvailableAt, p.InPlaceAt = timeOrZero(triedAt), timeOrZero(bestAvailableAt), timeOrZero(inPlaceAt)
	return p
}

func storedJSON(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) string {
	t.Helper()
	var stored string
	if err := pool.QueryRow(t.Context(), `SELECT evidence::text FROM download_upgrade_state WHERE track_id = $1`, id.UUID()).Scan(&stored); err != nil {
		t.Fatalf("read the stored JSON: %v", err)
	}
	return stored
}

func writeAndCompare(t *testing.T, pool *pgxpool.Pool, write progressWrite, id sharedids.TrackId) {
	t.Helper()
	store := persistence.NewPostgresUpgradeStore(pool)
	jsonBefore := ""
	if rowExists(t, pool, id) {
		jsonBefore = storedJSON(t, pool, id)
	}
	if err := write.write(t.Context(), store, id); err != nil {
		t.Fatalf("%s = %v", write.name, err)
	}
	if jsonBefore == "" {
		jsonBefore = "{}"
	}
	if got := storedJSON(t, pool, id); got != jsonBefore {
		t.Errorf("%s left the JSON %s, want it untouched as %s: the new code writes only the columns", write.name, got, jsonBefore)
	}
	state, err := store.State(t.Context(), id)
	if err != nil {
		t.Fatalf("State = %v", err)
	}
	if old := oldColourReads(t, pool, id); !sameUpgradeProgress(old, state.Progress) {
		t.Errorf("after %s bffb8913e reads %+v, the new code %+v", write.name, old, state.Progress)
	}
	if _, err := pool.Exec(t.Context(), oldColourWriteProgressJSONSQL, id.UUID()); err != nil {
		t.Fatalf("bffb8913e's JSON write after %s = %v, want nil", write.name, err)
	}
	if again, err := store.State(t.Context(), id); err != nil || !sameUpgradeProgress(again.Progress, state.Progress) {
		t.Errorf("after bffb8913e's JSON write State = %+v, %v, want the columns unchanged at %+v", again.Progress, err, state.Progress)
	}
}

func rowExists(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) bool {
	t.Helper()
	var rows int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM download_upgrade_state WHERE track_id = $1`, id.UUID()).Scan(&rows); err != nil {
		t.Fatalf("count the upgrade state rows: %v", err)
	}
	return rows == 1
}

func TestUpgradeStateColumnsTrigger_IsGone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	if triggerExists(t, pool, "download_upgrade_state", "download_upgrade_state_columns_from_evidence") {
		t.Error("the trigger download_upgrade_state_columns_from_evidence is still on download_upgrade_state")
	}
	if functionExists(t, pool, "download_upgrade_state_columns_from_evidence") {
		t.Error("download_upgrade_state_columns_from_evidence() is still there")
	}
	if !columnExists(t, pool, "download_upgrade_state", "evidence") {
		t.Error("download_upgrade_state.evidence is gone, but bffb8913e still writes it while it drains")
	}
}

func TestPostgresUpgradeStore_WritesOnlyTheColumnsWithNoTriggerAndTheOldColourReadsThemTheSame(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	sequence := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), sourceURL: sourceURL("sequence")})
	for _, write := range progressWrites() {
		t.Run(write.name+" on a track with no state", func(t *testing.T) {
			id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("first")})
			if rowExists(t, pool, id) {
				t.Fatal("the track has an upgrade state row, want none so the write takes its insert path")
			}
			writeAndCompare(t, pool, write, id)
			writeAndCompare(t, pool, write, id)
		})
		t.Run(write.name+" after every earlier write", func(t *testing.T) {
			writeAndCompare(t, pool, write, sequence)
		})
		t.Run(write.name+" on a row the old release left with JSON", func(t *testing.T) {
			id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("stale")})
			if _, err := pool.Exec(t.Context(), `INSERT INTO download_upgrade_state (track_id, evidence) VALUES ($1, $2::jsonb)`, id.UUID(), staleOldReleaseJSON); err != nil {
				t.Fatalf("store the old release's JSON: %v", err)
			}
			writeAndCompare(t, pool, write, id)
		})
	}
}
