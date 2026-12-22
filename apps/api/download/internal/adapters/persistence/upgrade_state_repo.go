package persistence

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUpgradeStore struct {
	pool *pgxpool.Pool
}

var (
	_ ports.UpgradeStore = (*PostgresUpgradeStore)(nil)
	_ ports.UpgradeState = (*PostgresUpgradeStore)(nil)
)

func NewPostgresUpgradeStore(pool *pgxpool.Pool) *PostgresUpgradeStore {
	return &PostgresUpgradeStore{pool: pool}
}

func trackWriteError(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, core.ErrTrackMissing)
	}
	return storeError(op, err)
}

const upgradeCandidatesSQL = `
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

func worstFirstGrades() []string {
	grades := core.WorstFirst()
	names := make([]string, len(grades))
	for i, g := range grades {
		names[i] = string(g)
	}
	return names
}

func settledGrades() []string {
	grades := core.SettledGrades()
	names := make([]string, len(grades))
	for i, g := range grades {
		names[i] = string(g)
	}
	return names
}

var ErrNoUpgradableStatuses = errors.New("upgrade selection names no upgradable status")

func (s *PostgresUpgradeStore) Candidates(ctx context.Context, selection core.UpgradeSelection) ([]core.UpgradeCandidate, error) {
	if len(selection.Upgradable) == 0 {
		return nil, ErrNoUpgradableStatuses
	}
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	rows, err := s.pool.Query(ctx, upgradeCandidatesSQL,
		selection.Limit, selection.Generation, selection.RetryAfter.Seconds(), selection.MaxQueued, selection.CheckInPlace,
		selection.LowBitrateFloorKbps, worstFirstGrades(),
		core.StatusWires(selection.Upgradable), string(core.Ungraded), settledGrades(), string(core.GradeA), core.LowBitrateSourceFormatID)
	if err != nil {
		return nil, storeError("select upgrade candidates", err)
	}
	defer rows.Close()
	candidates, err := pgx.CollectRows(rows, scanUpgradeCandidate)
	if err != nil {
		return nil, storeError("read upgrade candidates", err)
	}
	return candidates, nil
}

func scanUpgradeCandidate(row pgx.CollectableRow) (core.UpgradeCandidate, error) {
	var trackID, userID uuid.UUID
	var grade string
	if err := row.Scan(&trackID, &userID, &grade); err != nil {
		return core.UpgradeCandidate{}, fmt.Errorf("scan upgrade candidate: %w", err)
	}
	return core.UpgradeCandidate{TrackID: ids.TrackIdFromUUID(trackID), UserID: ids.NewUserId(userID), Grade: grade}, nil
}

const noteUpgradeAttemptSQL = `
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

func (s *PostgresUpgradeStore) NoteAttempt(ctx context.Context, trackID ids.TrackId, attempt core.UpgradeAttempt) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	counted := 0
	if attempt.CountsAsTry {
		counted = 1
	}
	var tries int
	err := s.pool.QueryRow(ctx, noteUpgradeAttemptSQL,
		trackID.UUID(), attempt.RejectedSourceKey, counted, core.MaxRejectedSourceKeys, attempt.Outcome).Scan(&tries)
	if err != nil {
		return 0, trackWriteError("note upgrade attempt", err)
	}
	return tries, nil
}

const giveUpUpgradeSQL = `
INSERT INTO download_upgrade_state AS s (track_id, evidence)
SELECT t.id, jsonb_build_object(
		'best_available_generation', $2::int,
		'best_available_reason', $3::text,
		'best_available_at', now(),
		'upgrade_tries', 0)
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	evidence = s.evidence || EXCLUDED.evidence`

func (s *PostgresUpgradeStore) GiveUp(ctx context.Context, trackID ids.TrackId, generation int, reason string) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	if _, err := s.pool.Exec(ctx, giveUpUpgradeSQL, trackID.UUID(), generation, reason); err != nil {
		return storeError("give up upgrade", err)
	}
	return nil
}

const recordInPlaceStateSQL = `
INSERT INTO download_upgrade_state AS s (track_id, evidence)
SELECT t.id, jsonb_strip_nulls(jsonb_build_object(
		'in_place_generation', $2::int,
		'in_place_at', now(),
		'in_place_basis', NULLIF($3::text, ''),
		'in_place_bit_error_rate', NULLIF($4::float8, 0)))
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	evidence = (s.evidence - 'in_place_failures') || EXCLUDED.evidence`

func (s *PostgresUpgradeStore) RecordInPlaceState(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	if _, err := s.pool.Exec(ctx, recordInPlaceStateSQL, trackID.UUID(), record.Generation, record.Basis, record.BitErrorRate); err != nil {
		return storeError("record in-place state", err)
	}
	return nil
}

const noteInPlaceErrorSQL = `
INSERT INTO download_upgrade_state AS s (track_id, evidence)
SELECT t.id, jsonb_build_object('upgrade_tried_at', now(), 'in_place_failures', 1)
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	evidence = s.evidence || jsonb_build_object(
		'upgrade_tried_at', now(),
		'in_place_failures', COALESCE((s.evidence->>'in_place_failures')::int, 0) + 1)
RETURNING (evidence->>'in_place_failures')::int`

func (s *PostgresUpgradeStore) NoteInPlaceError(ctx context.Context, trackID ids.TrackId) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var errCount int
	if err := s.pool.QueryRow(ctx, noteInPlaceErrorSQL, trackID.UUID()).Scan(&errCount); err != nil {
		return 0, trackWriteError("note in-place failure", err)
	}
	return errCount, nil
}

func (s *PostgresUpgradeStore) State(ctx context.Context, trackID ids.TrackId) (core.UpgradeStateSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var snapshot core.UpgradeStateSnapshot
	var stored []byte
	err := s.pool.QueryRow(ctx,
		`SELECT evidence, rejected_source_keys FROM download_upgrade_state WHERE track_id = $1`,
		trackID.UUID()).Scan(&stored, &snapshot.RejectedSourceKeys)
	if errors.Is(err, pgx.ErrNoRows) {
		return core.UpgradeStateSnapshot{}, nil
	}
	if err != nil {
		return core.UpgradeStateSnapshot{}, storeError("read upgrade state", err)
	}
	if snapshot.Progress, err = evidence.ReadUpgradeProgress(stored); err != nil {
		return core.UpgradeStateSnapshot{}, fmt.Errorf("read the upgrade state of track %s: %w", trackID, err)
	}
	return snapshot, nil
}

const lockTrackSQL = `SELECT 1 FROM library_track_acquisition WHERE id = $1 FOR NO KEY UPDATE`

const readClaimNumberSQL = `SELECT attempts FROM download_jobs WHERE track_id = $1 FOR SHARE`

func checkClaimNumber(ctx context.Context, tx pgx.Tx, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	var current core.ClaimNumber
	err := tx.QueryRow(ctx, readClaimNumberSQL, trackID.UUID()).Scan(&current)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return storeError("read the current claim number", err)
	}
	if err := claimNumber.CheckAgainst(current); err != nil {
		return fmt.Errorf("settle track %s: %w", trackID, err)
	}
	return nil
}

const ensureUpgradeStateSQL = `
INSERT INTO download_upgrade_state (track_id) SELECT id FROM library_track_acquisition WHERE id = $1 ON CONFLICT (track_id) DO NOTHING`

const lockUpgradeStateSQL = `SELECT rejected_source_keys FROM download_upgrade_state WHERE track_id = $1 FOR UPDATE`

const settleUpgradeStateSQL = `
UPDATE download_upgrade_state
SET rejected_source_keys = $2,
	evidence = CASE WHEN $3::boolean THEN '{}'::jsonb ELSE evidence END
WHERE track_id = $1`

func (s *PostgresUpgradeStore) SettleAcquisition(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, settlement core.UpgradeSettlement) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, lockTrackSQL, trackID.UUID()); err != nil {
			return storeError("lock track", err)
		}
		if err := checkClaimNumber(ctx, tx, trackID, claimNumber); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, ensureUpgradeStateSQL, trackID.UUID()); err != nil {
			return storeError("ensure upgrade state", err)
		}
		var existing []core.SourceKey
		if err := tx.QueryRow(ctx, lockUpgradeStateSQL, trackID.UUID()).Scan(&existing); err != nil {
			return trackWriteError("lock upgrade state", err)
		}
		merged := core.AppendRejectedSourceKeys(existing, settlement.RejectedSourceKeys)
		if merged == nil {
			merged = []core.SourceKey{}
		}
		if _, err := tx.Exec(ctx, settleUpgradeStateSQL, trackID.UUID(), merged, settlement.Evidence == core.ResetEvidence); err != nil {
			return storeError("settle upgrade state", err)
		}
		return nil
	})
	if err != nil {
		return storeError("settle acquisition state", err)
	}
	return nil
}
