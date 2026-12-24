package persistence

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAcquisitionEvidence struct {
	pool *pgxpool.Pool
}

var _ ports.AcquisitionEvidence = (*PostgresAcquisitionEvidence)(nil)

func NewPostgresAcquisitionEvidence(pool *pgxpool.Pool) *PostgresAcquisitionEvidence {
	return &PostgresAcquisitionEvidence{pool: pool}
}

const readAcquisitionEvidenceSQL = `
SELECT verdict, fingerprint_score, duration_delta_seconds, channel, qualifiers, resolved, source_title,
	isrc_source, source_kind, pipeline_generation, COALESCE(grade, ''), source_format_id, source_kbps, completed_at
FROM download_acquisition_evidence WHERE track_id = $1`

func (s *PostgresAcquisitionEvidence) Evidence(ctx context.Context, trackID ids.TrackId) (core.AcquisitionEvidence, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var e core.AcquisitionEvidence
	var completedAt *time.Time
	err := s.pool.QueryRow(ctx, readAcquisitionEvidenceSQL, trackID.UUID()).Scan(
		&e.Verdict, &e.FingerprintScore, &e.DurationDeltaSeconds, &e.Channel, &e.Qualifiers, &e.Resolved, &e.SourceTitle,
		&e.ISRCSource, &e.SourceKind, &e.PipelineGeneration, &e.Grade, &e.SourceFormatID, &e.SourceKbps, &completedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return core.AcquisitionEvidence{}, nil
	}
	if err != nil {
		return core.AcquisitionEvidence{}, storeError("read the acquisition evidence", err)
	}
	if len(e.Qualifiers) == 0 {
		e.Qualifiers = nil
	}
	e.CompletedAt = timeOrZero(completedAt).UTC()
	return e, nil
}

const writeAcquisitionEvidenceSQL = `
INSERT INTO download_acquisition_evidence (track_id, verdict, fingerprint_score, duration_delta_seconds, channel,
	qualifiers, resolved, source_title, isrc_source, source_kind, pipeline_generation, grade, source_format_id,
	source_kbps, completed_at, user_upload_mismatch)
VALUES ($1, $2, $3, $4, $5, COALESCE($6::text[], '{}'), $7, $8, $9, $10, $11, NULLIF($12::text, ''), $13, $14, $15, false)
ON CONFLICT (track_id) DO UPDATE SET
	verdict = EXCLUDED.verdict,
	fingerprint_score = EXCLUDED.fingerprint_score,
	duration_delta_seconds = EXCLUDED.duration_delta_seconds,
	channel = EXCLUDED.channel,
	qualifiers = EXCLUDED.qualifiers,
	resolved = EXCLUDED.resolved,
	source_title = EXCLUDED.source_title,
	isrc_source = EXCLUDED.isrc_source,
	source_kind = EXCLUDED.source_kind,
	pipeline_generation = EXCLUDED.pipeline_generation,
	grade = EXCLUDED.grade,
	source_format_id = EXCLUDED.source_format_id,
	source_kbps = EXCLUDED.source_kbps,
	completed_at = EXCLUDED.completed_at,
	user_upload_mismatch = EXCLUDED.user_upload_mismatch`

func (s *PostgresAcquisitionEvidence) Stage(trackID ids.TrackId, evidence core.AcquisitionEvidence) database.Step {
	return database.StepOf(func(ctx context.Context, tx pgx.Tx) error {
		var completedAt *time.Time
		if !evidence.CompletedAt.IsZero() {
			completedAt = &evidence.CompletedAt
		}
		_, err := tx.Exec(ctx, writeAcquisitionEvidenceSQL, trackID.UUID(),
			evidence.Verdict, evidence.FingerprintScore, evidence.DurationDeltaSeconds, evidence.Channel, evidence.Qualifiers,
			evidence.Resolved, evidence.SourceTitle, string(evidence.ISRCSource), string(evidence.SourceKind),
			evidence.PipelineGeneration, string(evidence.Grade), string(evidence.SourceFormatID), evidence.SourceKbps, completedAt)
		if err != nil {
			return storeError("write the acquisition evidence", err)
		}
		return nil
	})
}

var errLibraryStep = errors.New("library's step of the in-place verdict failed")

const storedGradeForInPlaceSQL = `SELECT COALESCE(grade, '') FROM download_acquisition_evidence WHERE track_id = $1`

const recordInPlaceVerdictSQL = `
INSERT INTO download_acquisition_evidence AS e (track_id, verdict, fingerprint_score, grade, user_upload_mismatch)
VALUES ($1, $2, $3, NULLIF($4::text, ''), $5)
ON CONFLICT (track_id) DO UPDATE SET
	verdict = CASE WHEN $2::text = '' THEN e.verdict ELSE $2::text END,
	fingerprint_score = CASE WHEN $3::float8 <> 0 THEN $3::float8 WHEN $6::boolean THEN 0 ELSE e.fingerprint_score END,
	grade = COALESCE(NULLIF($4::text, ''), e.grade),
	user_upload_mismatch = e.user_upload_mismatch OR $5::boolean`

func (s *PostgresAcquisitionEvidence) RecordInPlaceVerdict(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord, library ports.InPlaceVerdicts) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := library.LockCheckedFile(trackID, record.AudioRef).Run(ctx, tx); err != nil {
			return fmt.Errorf("%w: lock the checked file: %w", errLibraryStep, err)
		}
		var stored string
		err := tx.QueryRow(ctx, storedGradeForInPlaceSQL, trackID.UUID()).Scan(&stored)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read the stored grade: %w", err)
		}
		grade, _ := core.GradeWrittenInPlace(core.Grade(stored), record)
		if err := library.MirrorInPlaceVerdict(trackID, record, grade).Run(ctx, tx); err != nil {
			return fmt.Errorf("%w: mirror the verdict: %w", errLibraryStep, err)
		}
		if _, err := tx.Exec(ctx, recordInPlaceVerdictSQL, trackID.UUID(), record.Verdict, record.Score, string(grade),
			record.UserUploadMismatch, record.DropsScore()); err != nil {
			return fmt.Errorf("write the in-place verdict: %w", err)
		}
		return nil
	})
	switch {
	case errors.Is(err, database.ErrRowChanged):
		return false, nil
	case errors.Is(err, errLibraryStep):
		return false, fmt.Errorf("record the in-place verdict: %w", err)
	case err != nil:
		return false, storeError("record the in-place verdict", err)
	}
	return true, nil
}
