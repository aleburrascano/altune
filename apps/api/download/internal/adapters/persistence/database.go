package persistence

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	sqlStateForeignKeyViolation = "23503"
	sqlStateCheckViolation      = "23514"
)

func brokenConstraint(err error) (broken error, ok bool) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return nil, false
	}
	ownRow := strings.HasPrefix(pgErr.TableName, "download_")
	switch {
	case pgErr.Code != sqlStateForeignKeyViolation && pgErr.Code != sqlStateCheckViolation:
		return nil, false
	case !ownRow:
		return core.ErrLibraryRowRefused, true
	case pgErr.Code == sqlStateForeignKeyViolation:
		return core.ErrTrackMissing, true
	}
	return core.ErrRowRefused, true
}

func storeError(op string, err error) error {
	if _, kinded := core.KindOf(err); kinded {
		return fmt.Errorf("%s: %w", op, err)
	}
	cause, broken := brokenConstraint(err)
	switch {
	case broken:
	case errors.Is(err, context.Canceled):
		cause = context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		cause = context.DeadlineExceeded
	case database.IsTransient(err):
		cause = core.ErrStoreUnavailable
	default:
		return fmt.Errorf("%s: %s", op, err.Error())
	}
	return fmt.Errorf("%s: %w: %s", op, cause, err.Error())
}

type Database struct{ pool *pgxpool.Pool }

var _ ports.Database = (*Database)(nil)

func NewDatabase(pool *pgxpool.Pool) ports.Database {
	if pool == nil {
		return nil
	}
	return &Database{pool: pool}
}

func (db *Database) UnqueuedTracks() ports.UnqueuedTrackFinder {
	return NewPostgresUnqueuedTracks(db.pool)
}

func (db *Database) RunningJobs() ports.RunningJobFinder {
	return NewPostgresRunningJobs(db.pool)
}

func (db *Database) Attempts() ports.AttemptFinder {
	return NewPostgresRunningJobs(db.pool)
}

func (db *Database) Rejections() ports.RejectionStore {
	return NewPostgresRejectionStore(db.pool)
}

func (db *Database) Outcomes() ports.OutcomeRecorder {
	return NewPostgresOutcomeStore(db.pool)
}

func (db *Database) Upgrades() ports.UpgradeRecords {
	return NewPostgresUpgradeStore(db.pool)
}

func (db *Database) Cooldowns() ports.CooldownStore {
	return NewPostgresCooldownStore(db.pool)
}

func (db *Database) JobQueue(requeuer ports.RequeueRules) ports.QueueFactory {
	queue := MustNewPostgresJobQueue(db.pool, requeuer)
	return func(chan<- struct{}, clock.Func) ports.DownloadQueue { return queue }
}

func (db *Database) JobNotifier(sleep clock.Sleeper) ports.JobNotifier {
	return MustNewPostgresJobNotifier(db.pool, sleep)
}

func (db *Database) EventOutbox() ports.EventOutbox {
	return NewPostgresEventOutbox(db.pool)
}

func (db *Database) AcquisitionEvidence() ports.AcquisitionEvidence {
	return NewPostgresAcquisitionEvidence(db.pool)
}

func (db *Database) Retention() (outcomes, rejections ports.RetentionPruner) {
	return NewPostgresOutcomeStore(db.pool), NewPostgresRejectionStore(db.pool)
}
