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
	AND (t.has_source_url OR ($5::boolean AND COALESCE(s.in_place_generation, 0) < $2))
	AND j.available_at IS NULL
	AND COALESCE(t.grade, $9::text) <> ALL($10::text[])
	AND (
		COALESCE(t.grade, $9::text) <> $11::text
		OR ($5::boolean AND COALESCE(s.in_place_generation, 0) < $2)
		OR ($6::int > 0 AND (
			t.source_format_id = $12::text
			OR COALESCE(t.source_kbps, 0) BETWEEN 1 AND $6::int - 1))
	)
	AND COALESCE(s.best_available_generation, 0) < $2
	AND COALESCE(s.upgrade_tried_at, '-infinity') < now() - make_interval(secs => $3)
	AND (
		SELECT count(*) FROM download_jobs q
		WHERE q.job_kind = 'upgrade' AND q.available_at IS NOT NULL
	) < $4
ORDER BY array_position($7::text[], COALESCE(t.grade, $9::text)) ASC NULLS FIRST,
	s.upgrade_tried_at ASC NULLS FIRST,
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

const writeProgressJSONSQL = `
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

func writeProgressJSON(ctx context.Context, tx pgx.Tx, trackID ids.TrackId) error {
	if _, err := tx.Exec(ctx, writeProgressJSONSQL, trackID.UUID()); err != nil {
		return storeError("write the upgrade progress JSON", err)
	}
	return nil
}

func (s *PostgresUpgradeStore) writeProgress(ctx context.Context, trackID ids.TrackId, write func(pgx.Tx) error) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := write(tx); err != nil {
			return err
		}
		return writeProgressJSON(ctx, tx, trackID)
	})
	if err != nil {
		return fmt.Errorf("write the upgrade progress: %w", err)
	}
	return nil
}

const noteUpgradeAttemptSQL = `
INSERT INTO download_upgrade_state AS s (track_id, upgrade_tried_at, upgrade_tries, upgrade_last_outcome, rejected_source_keys)
SELECT t.id, now(), $3::int, $5::text, CASE WHEN $2::text = '' THEN '{}'::text[] ELSE ARRAY[$2::text] END
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	upgrade_tried_at = now(),
	upgrade_tries = COALESCE(s.upgrade_tries, 0) + $3::int,
	upgrade_last_outcome = $5::text,
	rejected_source_keys = CASE
		WHEN $2::text = '' OR $2::text = ANY(s.rejected_source_keys) THEN s.rejected_source_keys
		ELSE (array_append(s.rejected_source_keys, $2::text))[
			greatest(cardinality(s.rejected_source_keys) + 2 - $4::int, 1):]
	END
RETURNING upgrade_tries`

func (s *PostgresUpgradeStore) NoteAttempt(ctx context.Context, trackID ids.TrackId, attempt core.UpgradeAttempt) (int, error) {
	counted := 0
	if attempt.CountsAsTry {
		counted = 1
	}
	var tries int
	err := s.writeProgress(ctx, trackID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, noteUpgradeAttemptSQL,
			trackID.UUID(), attempt.RejectedSourceKey, counted, core.MaxRejectedSourceKeys, attempt.Outcome).Scan(&tries)
		if err != nil {
			return trackWriteError("note upgrade attempt", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return tries, nil
}

const giveUpUpgradeSQL = `
INSERT INTO download_upgrade_state AS s (track_id, best_available_generation, best_available_reason, best_available_at, upgrade_tries)
SELECT t.id, $2::int, $3::text, now(), 0
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	best_available_generation = EXCLUDED.best_available_generation,
	best_available_reason = EXCLUDED.best_available_reason,
	best_available_at = EXCLUDED.best_available_at,
	upgrade_tries = EXCLUDED.upgrade_tries`

func (s *PostgresUpgradeStore) GiveUp(ctx context.Context, trackID ids.TrackId, generation int, reason string) error {
	return s.writeProgress(ctx, trackID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, giveUpUpgradeSQL, trackID.UUID(), generation, reason); err != nil {
			return storeError("give up upgrade", err)
		}
		return nil
	})
}

const recordInPlaceStateSQL = `
INSERT INTO download_upgrade_state AS s (track_id, in_place_generation, in_place_at, in_place_basis, in_place_bit_error_rate)
SELECT t.id, $2::int, now(), NULLIF($3::text, ''), NULLIF($4::float8, 0)
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	in_place_generation = EXCLUDED.in_place_generation,
	in_place_at = EXCLUDED.in_place_at,
	in_place_basis = COALESCE(EXCLUDED.in_place_basis, s.in_place_basis),
	in_place_bit_error_rate = COALESCE(EXCLUDED.in_place_bit_error_rate, s.in_place_bit_error_rate),
	in_place_failures = NULL`

func (s *PostgresUpgradeStore) RecordInPlaceState(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord) error {
	return s.writeProgress(ctx, trackID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, recordInPlaceStateSQL, trackID.UUID(), record.Generation, record.Basis, record.BitErrorRate); err != nil {
			return storeError("record in-place state", err)
		}
		return nil
	})
}

const noteInPlaceErrorSQL = `
INSERT INTO download_upgrade_state AS s (track_id, upgrade_tried_at, in_place_failures)
SELECT t.id, now(), 1
FROM library_track_acquisition t WHERE t.id = $1 FOR NO KEY UPDATE OF t
ON CONFLICT (track_id) DO UPDATE SET
	upgrade_tried_at = now(),
	in_place_failures = COALESCE(s.in_place_failures, 0) + 1
RETURNING in_place_failures`

func (s *PostgresUpgradeStore) NoteInPlaceError(ctx context.Context, trackID ids.TrackId) (int, error) {
	var errCount int
	err := s.writeProgress(ctx, trackID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, noteInPlaceErrorSQL, trackID.UUID()).Scan(&errCount); err != nil {
			return trackWriteError("note in-place failure", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return errCount, nil
}

const readUpgradeStateSQL = `
SELECT rejected_source_keys, upgrade_tried_at, COALESCE(upgrade_tries, 0), COALESCE(upgrade_last_outcome, ''),
	COALESCE(best_available_generation, 0), COALESCE(best_available_reason, ''), best_available_at,
	COALESCE(in_place_generation, 0), in_place_at, COALESCE(in_place_basis, ''),
	COALESCE(in_place_bit_error_rate, 0), COALESCE(in_place_failures, 0)
FROM download_upgrade_state WHERE track_id = $1`

func (s *PostgresUpgradeStore) State(ctx context.Context, trackID ids.TrackId) (core.UpgradeStateSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var snapshot core.UpgradeStateSnapshot
	progress := &snapshot.Progress
	var triedAt, bestAvailableAt, inPlaceAt *time.Time
	err := s.pool.QueryRow(ctx, readUpgradeStateSQL, trackID.UUID()).Scan(&snapshot.RejectedSourceKeys,
		&triedAt, &progress.Tries, &progress.LastOutcome,
		&progress.BestAvailableGeneration, &progress.BestAvailableReason, &bestAvailableAt,
		&progress.InPlaceGeneration, &inPlaceAt, &progress.InPlaceBasis,
		&progress.InPlaceBitErrorRate, &progress.InPlaceFailures)
	if errors.Is(err, pgx.ErrNoRows) {
		return core.UpgradeStateSnapshot{}, nil
	}
	if err != nil {
		return core.UpgradeStateSnapshot{}, storeError("read upgrade state", err)
	}
	progress.TriedAt, progress.BestAvailableAt, progress.InPlaceAt = timeOrZero(triedAt), timeOrZero(bestAvailableAt), timeOrZero(inPlaceAt)
	return snapshot, nil
}

func timeOrZero(at *time.Time) time.Time {
	if at == nil {
		return time.Time{}
	}
	return *at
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

const settleUpgradeStateSQL = `UPDATE download_upgrade_state SET rejected_source_keys = $2 WHERE track_id = $1`

const resetProgressSQL = `
UPDATE download_upgrade_state
SET upgrade_tried_at = NULL, upgrade_tries = NULL, upgrade_last_outcome = NULL,
	best_available_generation = NULL, best_available_reason = NULL, best_available_at = NULL,
	in_place_generation = NULL, in_place_at = NULL, in_place_basis = NULL, in_place_bit_error_rate = NULL, in_place_failures = NULL
WHERE track_id = $1`

func resetProgress(ctx context.Context, tx pgx.Tx, trackID ids.TrackId) error {
	if _, err := tx.Exec(ctx, resetProgressSQL, trackID.UUID()); err != nil {
		return storeError("reset upgrade progress", err)
	}
	return writeProgressJSON(ctx, tx, trackID)
}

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
		if _, err := tx.Exec(ctx, settleUpgradeStateSQL, trackID.UUID(), merged); err != nil {
			return storeError("settle upgrade state", err)
		}
		if settlement.Evidence == core.ResetEvidence {
			return resetProgress(ctx, tx, trackID)
		}
		return nil
	})
	if err != nil {
		return storeError("settle acquisition state", err)
	}
	return nil
}
