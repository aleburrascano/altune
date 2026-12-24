package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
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
	lastMigrationBeforeTheEvidenceDrops  = "105_download_acquisition_evidence_backfill.sql"
	upgradeStateEvidenceDrop             = "106_download_upgrade_state_drop_evidence.sql"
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

func TestUpgradeStateColumnsTrigger_IsGone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	if triggerExists(t, pool, "download_upgrade_state", "download_upgrade_state_columns_from_evidence") {
		t.Error("the trigger download_upgrade_state_columns_from_evidence is still on download_upgrade_state")
	}
	if functionExists(t, pool, "download_upgrade_state_columns_from_evidence") {
		t.Error("download_upgrade_state_columns_from_evidence() is still there")
	}
}

func TestUpgradeStateEvidenceDrop_RunsTwiceOnAStateTheOldReleaseLeftAndKeepsItsProgress(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheEvidenceDrops)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("dropped")})
	tried := time.Date(2026, 12, 2, 8, 15, 30, 0, time.UTC)
	if _, err := pool.Exec(t.Context(), `INSERT INTO download_upgrade_state (track_id, evidence, upgrade_tries, upgrade_tried_at, rejected_source_keys)
		VALUES ($1, '{"upgrade_tries": 7}'::jsonb, 2, $2, '{yt:a}')`, id.UUID(), tried); err != nil {
		t.Fatalf("store a state with the JSON the old release left: %v", err)
	}

	dbtest.RunMigration(t, pool, upgradeStateEvidenceDrop)
	dbtest.RunMigration(t, pool, upgradeStateEvidenceDrop)

	if columnExists(t, pool, "download_upgrade_state", "evidence") {
		t.Error("download_upgrade_state.evidence is still there")
	}
	state, err := persistence.NewPostgresUpgradeStore(pool).State(t.Context(), id)
	if err != nil {
		t.Fatalf("State = %v", err)
	}
	if state.Progress.Tries != 2 || !state.Progress.TriedAt.Equal(tried) || len(state.RejectedSourceKeys) != 1 {
		t.Errorf("state after the drop = %+v, want 2 tries at %v and the rejected key kept", state, tried)
	}
}
