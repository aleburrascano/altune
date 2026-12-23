package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/correlation"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	longestEventName    = 64
	longestEventSubject = 512
	longestCorrelation  = 128
)

type refusedWrite struct {
	constraint string
	write      func(ctx context.Context, trackID ids.TrackId) error
}

func recordingOutcome(db *persistence.Database, spoil func(*core.AcquisitionOutcome)) func(context.Context, ids.TrackId) error {
	return func(ctx context.Context, trackID ids.TrackId) error {
		outcome := core.AcquisitionOutcome{TrackID: trackID, Outcome: core.JobSucceeded}
		spoil(&outcome)
		return db.Outcomes().Record(ctx, outcome)
	}
}

func stagingEvent(db *persistence.Database, begin func(context.Context, func(pgx.Tx) error) error, spoil func(*core.PipelineEvent)) func(context.Context, ids.TrackId) error {
	return func(ctx context.Context, trackID ids.TrackId) error {
		event := core.PipelineEvent{
			TrackID: trackID, Name: core.PipelineGradeWritten, Subject: "ref",
			OccurredAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		}
		spoil(&event)
		return begin(ctx, func(tx pgx.Tx) error {
			return db.EventOutbox().Stage([]core.PipelineEvent{event}).Run(ctx, tx)
		})
	}
}

func refusedOutcomes(db *persistence.Database) []refusedWrite {
	return []refusedWrite{
		{"download_outcomes_outcome_check", recordingOutcome(db, func(o *core.AcquisitionOutcome) { o.Outcome = core.JobRunning })},
		{"download_outcomes_elapsed_ms_check", recordingOutcome(db, func(o *core.AcquisitionOutcome) { o.ElapsedMs = -1 })},
		{"download_outcomes_source_kbps_check", recordingOutcome(db, func(o *core.AcquisitionOutcome) { o.Source.Kbps = -1 })},
		{"download_outcomes_stored_bytes_check", recordingOutcome(db, func(o *core.AcquisitionOutcome) { o.Stored.Bytes = -1 })},
		{"download_outcomes_run_check", recordingOutcome(db, func(o *core.AcquisitionOutcome) { o.Run = -1 })},
		{"download_outcomes_target_seconds_check", recordingOutcome(db, func(o *core.AcquisitionOutcome) { o.TargetSeconds = -1 })},
		{"download_outcomes_measured_seconds_check", recordingOutcome(db, func(o *core.AcquisitionOutcome) { o.MeasuredSeconds = -1 })},
	}
}

func TestDatabase_AValueThatBreaksACheckIsRefusedByNameAndKeepsTheDriverErrorInside(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	db, ok := persistence.NewDatabase(pool).(*persistence.Database)
	if !ok {
		t.Fatal("NewDatabase did not return the Postgres database")
	}
	inTx := func(ctx context.Context, work func(pgx.Tx) error) error { return database.InTx(ctx, pool, work) }
	writes := append(refusedOutcomes(db),
		refusedWrite{"download_cooldowns_kind_check", func(ctx context.Context, id ids.TrackId) error {
			_, _, _, err := db.Cooldowns().Reserve(ctx, id, "unknown", time.Minute)
			return err
		}},
		refusedWrite{"download_rejections_source_key_check", func(ctx context.Context, id ids.TrackId) error {
			return db.Rejections().Record(ctx, []core.CandidateRejectionRecord{{TrackID: id, Reason: "duration"}})
		}},
		refusedWrite{"download_jobs_job_kind_check", func(ctx context.Context, id ids.TrackId) error {
			return persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool}).Enqueue(ctx, id, "unknown", 0)
		}},
		refusedWrite{"download_event_outbox_name_check", stagingEvent(db, inTx, func(e *core.PipelineEvent) {
			e.Name = core.PipelineEventName(strings.Repeat("n", longestEventName+1))
		})},
		refusedWrite{"download_event_outbox_subject_check", stagingEvent(db, inTx, func(e *core.PipelineEvent) {
			e.Subject = strings.Repeat("s", longestEventSubject+1)
		})},
		refusedWrite{"download_event_outbox_correlation_check", stagingEvent(db, inTx, func(e *core.PipelineEvent) {
			e.Correlation = correlation.ID(strings.Repeat("c", longestCorrelation+1))
		})},
	)
	for _, refused := range writes {
		t.Run(refused.constraint, func(t *testing.T) {
			err := refused.write(t.Context(), insertFailedTrack(t, pool).ID)

			if !errors.Is(err, core.ErrRowRefused) || !strings.Contains(err.Error(), refused.constraint) {
				t.Errorf("write = %v, want ErrRowRefused naming %s", err, refused.constraint)
			}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				t.Errorf("write = %v, want no pgconn error in the chain", err)
			}
		})
	}
}

func TestDatabase_ANegativeFaultStreakIsRefusedByItsCheck(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	ctx := t.Context()
	track := insertFailedTrack(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO download_jobs (track_id) VALUES ($1) ON CONFLICT (track_id) DO NOTHING`, track.ID.UUID()); err != nil {
		t.Fatalf("insert the job row: %v", err)
	}

	_, err := pool.Exec(ctx, `UPDATE download_jobs SET fault_streak = -1 WHERE track_id = $1`, track.ID.UUID())

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" || pgErr.ConstraintName != "download_jobs_fault_streak_check" {
		t.Errorf("UPDATE fault_streak = -1: %v, want a check violation of download_jobs_fault_streak_check", err)
	}
}

type ruleBreakingRequeuer struct{ tracksRequeuer }

func (ruleBreakingRequeuer) RequeueStep([]ids.TrackId) database.Step {
	return database.StepOf(func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DO $$ BEGIN RAISE EXCEPTION 'a rule of the tracks table is broken' USING ERRCODE = 'check_violation', TABLE = 'tracks'; END $$`); err != nil {
			return fmt.Errorf("break a rule of the tracks table: %w", err)
		}
		return nil
	})
}

func TestDatabase_ABrokenRuleOfTheLibraryStoreIsReportedAsTheLibrarys(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, ruleBreakingRequeuer{tracksRequeuer{pool: pool}})

	err := queue.Enqueue(t.Context(), insertFailedTrack(t, pool).ID, core.JobKindAcquire, 0)

	if !errors.Is(err, core.ErrLibraryRowRefused) || errors.Is(err, core.ErrRowRefused) {
		t.Errorf("Enqueue = %v, want ErrLibraryRowRefused: the broken rule is on the library table", err)
	}
}
