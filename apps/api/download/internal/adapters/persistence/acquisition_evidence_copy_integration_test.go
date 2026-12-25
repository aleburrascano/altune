package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"reflect"
	"testing"
	"time"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	lastMigrationBeforeTheEvidenceTable = "102_download_upgrade_state_drop_columns_trigger.sql"
	evidenceTableMigration              = "103_download_acquisition_evidence.sql"
	lastMigrationBeforeTheCopyDrop      = "106_download_upgrade_state_drop_evidence.sql"
	copyTriggerDrop                     = "107_download_acquisition_evidence_drop_copy_trigger.sql"
)

var evidenceTableMigrations = []string{
	evidenceTableMigration,
	"104_download_acquisition_evidence_from_tracks.sql",
	"105_download_acquisition_evidence_backfill.sql",
}

type storedEvidenceShape struct {
	name     string
	stored   string
	want     core.AcquisitionEvidence
	mismatch bool
}

func deltaOf(seconds float64) *float64 { return &seconds }

func storedEvidenceShapes() []storedEvidenceShape {
	current := core.AcquisitionEvidence{
		Verdict: "hard", FingerprintScore: 0.93, DurationDeltaSeconds: deltaOf(1.5), Channel: "Artist - Topic", Qualifiers: []string{"live"},
		Resolved: true, SourceTitle: "Song", ISRCSource: core.ProofCatalog, SourceKind: core.OfficialAudio, PipelineGeneration: 3,
		Grade: core.GradeA, SourceFormatID: "251", SourceKbps: 128, CompletedAt: time.Date(2026, 12, 1, 10, 0, 0, 500_000_000, time.UTC),
	}
	return []storedEvidenceShape{
		{"the codec's current shape", `{"verdict":"hard","acoustid_score":0.93,"duration_delta_seconds":1.5,"channel":"Artist - Topic","qualifiers":["live"],"resolved":true,"source_title":"Song","isrc_source":"catalog","source_kind":"art_track","pipeline_generation":3,"grade":"A","source_format_id":"251","source_kbps":128,"completed_at":"2026-12-01T10:00:00.5Z"}`, current, false},
		{"every key zero", `{"verdict":"","acoustid_score":0,"duration_delta_seconds":null,"channel":"","qualifiers":null,"resolved":false,"source_title":"","isrc_source":"","source_kind":"","pipeline_generation":0,"grade":""}`, core.AcquisitionEvidence{}, false},
		{
			"an old shape with stale upgrade keys and dead keys", `{"grade": "B", "channel": "Some Channel", "verdict": "soft", "resolved": true, "qualifiers": null, "in_place_at": "2026-11-01T09:00:00.123456+00:00", "source_kind": "official_video", "backfill_run": "2026-10-backfill", "isrc_set_hit": true, "source_title": "Song (Official Video)", "upgrade_tries": 2, "acoustid_score": 0.81, "in_place_basis": "acoustid", "upgrade_tried_at": "2026-11-02T08:15:30.123456+00:00", "best_available_at": "2026-11-03T00:00:00+00:00", "in_place_generation": 1, "pipeline_generation": 2, "best_available_reason": "no source graded above B", "duration_delta_seconds": -0.4, "in_place_bit_error_rate": 0.06, "best_available_generation": 2}`,
			core.AcquisitionEvidence{
				Verdict: "soft", FingerprintScore: 0.81, DurationDeltaSeconds: deltaOf(-0.4), Channel: "Some Channel", Resolved: true,
				SourceTitle: "Song (Official Video)", SourceKind: core.OfficialVideo, PipelineGeneration: 2, Grade: core.GradeB,
			},
			false,
		},
		{
			"a verdict written by library", `{"grade": "A", "verdict": "preview", "acoustid_score": 0.97, "user_upload_mismatch": true}`,
			core.AcquisitionEvidence{Verdict: "preview", FingerprintScore: 0.97, Grade: core.GradeA},
			true,
		},
		{
			"a few keys", `{"grade": "C", "source_kind": "fan_upload", "pipeline_generation": 1}`,
			core.AcquisitionEvidence{Grade: core.GradeC, SourceKind: core.FanUpload, PipelineGeneration: 1},
			false,
		},
		{"only upgrade keys", `{"in_place_at": "2026-11-01T09:00:00+00:00", "in_place_generation": 2}`, core.AcquisitionEvidence{}, false},
	}
}

func insertTrackWithEvidence(t *testing.T, pool *pgxpool.Pool, stored *string) sharedids.TrackId {
	t.Helper()
	ctx := t.Context()
	id := sharedids.TrackIdFromUUID(sharedids.Real())
	if _, err := pool.Exec(ctx,
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, audio_ref, audio_source_url, acquisition_evidence)
		 VALUES ($1, $2, 'Song', 'Artist', 'Album', $3, 'ready', $4, 'https://www.youtube.com/watch?v=copy', $5::jsonb)`,
		id.UUID(), sharedids.Real(), sharedids.Real().String(), "u/"+id.String()+".mp3", stored); err != nil {
		t.Fatalf("insert a track with evidence: %v", err)
	}
	return id
}

func storedEvidenceOf(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) core.AcquisitionEvidence {
	t.Helper()
	got, err := persistence.NewPostgresAcquisitionEvidence(pool).Evidence(t.Context(), id)
	if err != nil {
		t.Fatalf("read the evidence of %s: %v", id, err)
	}
	return got
}

func evidenceRows(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) int {
	t.Helper()
	var rows int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM download_acquisition_evidence WHERE track_id = $1`, id.UUID()).Scan(&rows); err != nil {
		t.Fatalf("count the evidence rows of %s: %v", id, err)
	}
	return rows
}

func uploadMismatchOf(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) bool {
	t.Helper()
	var mismatch bool
	if err := pool.QueryRow(t.Context(), `SELECT user_upload_mismatch FROM download_acquisition_evidence WHERE track_id = $1`, id.UUID()).Scan(&mismatch); err != nil {
		t.Fatalf("read the upload mismatch of %s: %v", id, err)
	}
	return mismatch
}

func checkCopiedShape(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId, shape storedEvidenceShape) {
	t.Helper()
	if got := storedEvidenceOf(t, pool, id); !reflect.DeepEqual(got, shape.want) {
		t.Errorf("evidence read from the table = %+v, want %+v", got, shape.want)
	}
	if got := uploadMismatchOf(t, pool, id); got != shape.mismatch {
		t.Errorf("user_upload_mismatch = %v, want %v", got, shape.mismatch)
	}
}

func seedTracksWithEvidence(t *testing.T, pool *pgxpool.Pool, rows int) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, acquisition_evidence)
		SELECT gen_random_uuid(), gen_random_uuid(), 'Seeded', 'Artist', 'Album', 'seeded-' || g, 'ready',
			'{"grade": "C", "source_kbps": 96, "pipeline_generation": 2}'::jsonb
		FROM generate_series(1, $1) g`, rows); err != nil {
		t.Fatalf("seed %d tracks with evidence: %v", rows, err)
	}
}

func TestAcquisitionEvidenceCopy_TheBackfillCopiesEveryStoredShapeInBatches(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheEvidenceTable)
	shapes := storedEvidenceShapes()
	seeded := make([]sharedids.TrackId, len(shapes))
	for i, shape := range shapes {
		seeded[i] = insertTrackWithEvidence(t, pool, &shape.stored)
	}
	none := insertTrackWithEvidence(t, pool, nil)
	seedTracksWithEvidence(t, pool, rowsPastOneBackfillBatch)

	for _, migration := range evidenceTableMigrations {
		dbtest.RunMigration(t, pool, migration)
	}

	for i, shape := range shapes {
		t.Run(shape.name, func(t *testing.T) { checkCopiedShape(t, pool, seeded[i], shape) })
	}
	if rows := evidenceRows(t, pool, none); rows != 0 {
		t.Errorf("a track with no evidence has %d rows after the backfill, want 0", rows)
	}
	var filled int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM download_acquisition_evidence WHERE grade = 'C' AND source_kbps = 96 AND pipeline_generation = 2`).Scan(&filled); err != nil {
		t.Fatalf("count the filled rows: %v", err)
	}
	if want := rowsPastOneBackfillBatch; filled != want {
		t.Errorf("%d rows hold the seeded evidence, want %d: every batch is copied", filled, want)
	}
}

func TestAcquisitionEvidenceCopy_TheBackfillKeepsARowWrittenAfterItsBatchWasRead(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheEvidenceTable)
	every := storedEvidenceShapes()[0].stored
	id := insertTrackWithEvidence(t, pool, &every)
	dbtest.RunMigration(t, pool, evidenceTableMigrations[0])
	dbtest.RunMigration(t, pool, evidenceTableMigrations[1])
	if _, err := pool.Exec(t.Context(), `INSERT INTO download_acquisition_evidence (track_id, verdict) VALUES ($1, 'newer')`, id.UUID()); err != nil {
		t.Fatalf("write a newer row: %v", err)
	}

	dbtest.RunMigration(t, pool, evidenceTableMigrations[2])

	if got := storedEvidenceOf(t, pool, id).Verdict; got != "newer" {
		t.Errorf("verdict after the backfill = %q, want the newer row kept", got)
	}
}

func TestAcquisitionEvidenceTable_TheDatabaseRefusesWrongRows(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	cases := map[string]string{
		"an orphan":             `INSERT INTO download_acquisition_evidence (track_id) VALUES (gen_random_uuid())`,
		"a grade nobody knows":  `INSERT INTO download_acquisition_evidence (track_id, grade) VALUES ($1, 'Z')`,
		"negative kbps":         `INSERT INTO download_acquisition_evidence (track_id, source_kbps) VALUES ($1, -1)`,
		"a negative generation": `INSERT INTO download_acquisition_evidence (track_id, pipeline_generation) VALUES ($1, -1)`,
		"no verdict":            `INSERT INTO download_acquisition_evidence (track_id, verdict) VALUES ($1, NULL)`,
	}
	for name, insert := range cases {
		t.Run(name, func(t *testing.T) {
			id := insertTrackWithEvidence(t, pool, nil)
			args := []any{id.UUID()}
			if name == "an orphan" {
				args = nil
			}
			if _, err := pool.Exec(t.Context(), insert, args...); err == nil {
				t.Errorf("%s = nil, want the database to refuse it", insert)
			}
		})
	}
}

func TestAcquisitionEvidenceTable_TakesEveryGradeDownloadKnows(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	for _, grade := range append(core.WorstFirst(), core.BestAvailable) {
		t.Run(string(grade), func(t *testing.T) {
			id := insertTrackWithEvidence(t, pool, nil)
			if _, err := pool.Exec(t.Context(), `INSERT INTO download_acquisition_evidence (track_id, grade) VALUES ($1, $2)`, id.UUID(), string(grade)); err != nil {
				t.Errorf("store grade %q: %v, want it taken", grade, err)
			}
		})
	}
}

func TestAcquisitionEvidenceTable_DeletingTheTrackDeletesItsEvidence(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	id := insertTrackWithEvidence(t, pool, nil)
	storeEvidenceRow(t.Context(), t, pool, id, storedEvidenceShapes()[0].want)

	if _, err := pool.Exec(t.Context(), `DELETE FROM tracks WHERE id = $1`, id.UUID()); err != nil {
		t.Fatalf("delete the track: %v", err)
	}

	if rows := evidenceRows(t, pool, id); rows != 0 {
		t.Errorf("a deleted track keeps %d evidence rows, want 0", rows)
	}
}

func TestAcquisitionEvidenceCopyDrop_RunsTwiceKeepsEveryRowAndLeavesTheTableToDownload(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheCopyDrop)
	copied := storedEvidenceShapes()[0]
	id := insertTrackWithEvidence(t, pool, &copied.stored)

	dbtest.RunMigration(t, pool, copyTriggerDrop)
	dbtest.RunMigration(t, pool, copyTriggerDrop)

	if triggerExists(t, pool, "tracks", "tracks_copy_acquisition_evidence") {
		t.Error("the trigger tracks_copy_acquisition_evidence is still on tracks")
	}
	for _, function := range []string{"tracks_copy_acquisition_evidence", "download_acquisition_evidence_of"} {
		if functionExists(t, pool, function) {
			t.Errorf("%s() is still there", function)
		}
	}
	checkCopiedShape(t, pool, id, copied)
	if _, err := pool.Exec(t.Context(), `UPDATE tracks SET acquisition_evidence = '{"grade": "F"}' WHERE id = $1`, id.UUID()); err != nil {
		t.Fatalf("write library's JSON after the drop: %v", err)
	}
	if got := storedEvidenceOf(t, pool, id); got.Grade != copied.want.Grade {
		t.Errorf("grade after a JSON write = %q, want %q: nothing copies the JSON into download's row any more", got.Grade, copied.want.Grade)
	}
}
