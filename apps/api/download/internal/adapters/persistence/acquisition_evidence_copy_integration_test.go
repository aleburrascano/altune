package persistence_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	lastMigrationBeforeTheEvidenceTable = "102_download_upgrade_state_drop_columns_trigger.sql"
	evidenceTableMigration              = "103_download_acquisition_evidence.sql"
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

func TestAcquisitionEvidenceCopy_TheTriggerCopiesEveryStoredShapeWrittenToTheTrack(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	every := storedEvidenceShapes()[0].stored

	for _, shape := range storedEvidenceShapes() {
		t.Run("inserted "+shape.name, func(t *testing.T) {
			id := insertTrackWithEvidence(t, pool, &shape.stored)
			checkCopiedShape(t, pool, id, shape)
		})
		t.Run("every key updated to "+shape.name, func(t *testing.T) {
			id := insertTrackWithEvidence(t, pool, &every)
			if _, err := pool.Exec(t.Context(), `UPDATE tracks SET acquisition_evidence = $2::jsonb WHERE id = $1`, id.UUID(), shape.stored); err != nil {
				t.Fatalf("update the JSON: %v", err)
			}
			checkCopiedShape(t, pool, id, shape)
		})
	}
}

func TestAcquisitionEvidenceCopy_ATrackWithNoEvidenceHasNoRowAndLosesItsRowWhenTheEvidenceIsCleared(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	none := insertTrackWithEvidence(t, pool, nil)
	every := storedEvidenceShapes()[0].stored
	cleared := insertTrackWithEvidence(t, pool, &every)

	if _, err := pool.Exec(t.Context(), `UPDATE tracks SET acquisition_evidence = NULL WHERE id = $1`, cleared.UUID()); err != nil {
		t.Fatalf("clear the evidence: %v", err)
	}

	if rows := evidenceRows(t, pool, none); rows != 0 {
		t.Errorf("a track inserted with no evidence has %d evidence rows, want 0", rows)
	}
	if rows := evidenceRows(t, pool, cleared); rows != 0 {
		t.Errorf("a track whose evidence was cleared has %d evidence rows, want 0", rows)
	}
}

func TestAcquisitionEvidenceCopy_ATrackWriteThatLeavesTheEvidenceAloneLeavesTheRowAlone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	every := storedEvidenceShapes()[0].stored
	id := insertTrackWithEvidence(t, pool, &every)
	if _, err := pool.Exec(t.Context(), `UPDATE download_acquisition_evidence SET verdict = 'written by download' WHERE track_id = $1`, id.UUID()); err != nil {
		t.Fatalf("write the row as download does: %v", err)
	}

	if _, err := pool.Exec(t.Context(), `UPDATE tracks SET title = 'Renamed', acquisition_evidence = acquisition_evidence WHERE id = $1`, id.UUID()); err != nil {
		t.Fatalf("update the track as library does: %v", err)
	}

	if got := storedEvidenceOf(t, pool, id).Verdict; got != "written by download" {
		t.Errorf("verdict after a track write with the same JSON = %q, want the row left alone", got)
	}
}

func TestAcquisitionEvidenceCopy_ACorruptEvidenceIsRefusedWhenWrittenSoItNeverReadsAsNoEvidence(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	cases := map[string]string{
		"no object":                       `["hard"]`,
		"a grade nobody knows":            `{"grade": "Z"}`,
		"kbps that is text":               `{"source_kbps": "lots"}`,
		"a generation that is a fraction": `{"pipeline_generation": 2.5}`,
		"a time that is no time":          `{"completed_at": "not a time"}`,
		"qualifiers that are no list":     `{"qualifiers": "live"}`,
		"a score that is text":            `{"acoustid_score": "high"}`,
	}
	for name, stored := range cases {
		t.Run(name, func(t *testing.T) {
			id := sharedids.TrackIdFromUUID(sharedids.Real())
			_, err := pool.Exec(t.Context(),
				`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, acquisition_evidence)
				 VALUES ($1, $2, 'Song', 'Artist', 'Album', $3, 'ready', $4::jsonb)`,
				id.UUID(), sharedids.Real(), sharedids.Real().String(), stored)
			if err == nil {
				t.Errorf("writing %s = nil, want the database to refuse it", stored)
			}
		})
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

const (
	oldReleaseTrackUpdateSQL = `UPDATE tracks SET duration_seconds=$3, acquisition_status=$4, audio_ref=$5,
			failure_reason=$6, acquisition_provenance=$7, audio_source_url=$8,
			audio_version=$9, acquisition_started_at=$10,
			acquisition_confidence=$11, acquisition_evidence=$12,
			isrc=$13, audio_length_mismatch=$14, track_number=$16,
			version = version + 1
		WHERE id = $1 AND user_id = $2 AND version = $15
		RETURNING version`

	oldReleaseStoredGradeForVerdictSQL = `
SELECT COALESCE(acquisition_evidence->>'grade', '') FROM tracks
WHERE id = $1 AND audio_ref = $2 AND acquisition_status = $3
FOR NO KEY UPDATE`

	oldReleaseRecordInPlaceVerdictSQL = `
UPDATE tracks
SET acquisition_evidence = (COALESCE(acquisition_evidence, '{}'::jsonb) - CASE WHEN $6::boolean
			THEN ARRAY['acoustid_score'] ELSE '{}'::text[] END) || jsonb_strip_nulls(jsonb_build_object(
		'verdict', NULLIF($3::text, ''),
		'acoustid_score', NULLIF($4::float8, 0),
		'grade', NULLIF($5::text, ''),
		'user_upload_mismatch', CASE WHEN $7::boolean THEN true END)),
	version = version + 1
WHERE id = $1 AND audio_ref = $2 AND acquisition_status = $8`
)

type oldReleaseTrack struct {
	id      sharedids.TrackId
	user    sharedids.UserId
	ref     string
	version int
}

func insertPendingTrackAsOldRelease(t *testing.T, pool *pgxpool.Pool) oldReleaseTrack {
	t.Helper()
	track := oldReleaseTrack{id: sharedids.TrackIdFromUUID(sharedids.Real()), user: sharedids.NewUserId(sharedids.Real())}
	track.ref = "u/" + track.id.String() + ".mp3"
	if err := pool.QueryRow(t.Context(),
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status)
		 VALUES ($1, $2, 'Song', 'Artist', 'Album', $3, 'pending') RETURNING version`,
		track.id.UUID(), track.user.UUID(), sharedids.Real().String()).Scan(&track.version); err != nil {
		t.Fatalf("insert a pending track: %v", err)
	}
	return track
}

func (o *oldReleaseTrack) complete(ctx context.Context, t *testing.T, pool *pgxpool.Pool, evidence core.AcquisitionEvidence) {
	t.Helper()
	stored := string(downloadtest.StoredEvidence(evidence))
	if err := pool.QueryRow(ctx, oldReleaseTrackUpdateSQL, o.id.UUID(), o.user.UUID(),
		212, "ready", o.ref, nil, "verified", "https://www.youtube.com/watch?v=old", "v1", nil,
		0.9, stored, nil, false, o.version, nil).Scan(&o.version); err != nil {
		t.Fatalf("complete the track as the old release does: %v", err)
	}
}

func (o *oldReleaseTrack) recordVerdict(ctx context.Context, t *testing.T, pool *pgxpool.Pool, verdict string, score float64, grade string, dropScore, mismatch bool) {
	t.Helper()
	err := database.InTx(ctx, pool, func(tx pgx.Tx) error {
		var stored string
		if err := tx.QueryRow(ctx, oldReleaseStoredGradeForVerdictSQL, o.id.UUID(), o.ref, "ready").Scan(&stored); err != nil {
			return fmt.Errorf("read the stored grade as the old release does: %w", err)
		}
		_, err := tx.Exec(ctx, oldReleaseRecordInPlaceVerdictSQL, o.id.UUID(), o.ref, verdict, score, grade, dropScore, mismatch, "ready")
		return errtest.Surface(err)
	})
	if err != nil {
		t.Fatalf("record the verdict as the old release does: %v", err)
	}
}

func TestAcquisitionEvidenceCopy_TheOldReleasesWritesStillLandInTheTable(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	track := insertPendingTrackAsOldRelease(t, pool)
	completed := storedEvidenceShapes()[0].want

	track.complete(ctx, t, pool, completed)
	if got := storedEvidenceOf(t, pool, track.id); !reflect.DeepEqual(got, completed) {
		t.Errorf("after the old release's completion the table holds %+v, want %+v", got, completed)
	}

	track.recordVerdict(ctx, t, pool, "preview", 0, "B", true, true)
	afterVerdict := completed
	afterVerdict.Verdict, afterVerdict.FingerprintScore, afterVerdict.Grade = "preview", 0, core.GradeB
	if got := storedEvidenceOf(t, pool, track.id); !reflect.DeepEqual(got, afterVerdict) {
		t.Errorf("after the old release's verdict the table holds %+v, want %+v", got, afterVerdict)
	}
	if !uploadMismatchOf(t, pool, track.id) {
		t.Error("after the old release's verdict user_upload_mismatch = false, want true")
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
	every := storedEvidenceShapes()[0].stored
	id := insertTrackWithEvidence(t, pool, &every)

	if _, err := pool.Exec(t.Context(), `DELETE FROM tracks WHERE id = $1`, id.UUID()); err != nil {
		t.Fatalf("delete the track: %v", err)
	}

	if rows := evidenceRows(t, pool, id); rows != 0 {
		t.Errorf("a deleted track keeps %d evidence rows, want 0", rows)
	}
}
