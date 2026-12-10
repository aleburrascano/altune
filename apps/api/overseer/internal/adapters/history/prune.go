package history

import (
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const (
	pruneInterval = 10 * time.Minute
	PruneBatch    = 2000
	minuteOfAt    = "(at - ((at % 60000) + 60000) % 60000)"
)

const dropExpiredPointsSQL = `DELETE FROM points WHERE rowid IN (SELECT rowid FROM points WHERE at < ? LIMIT ?)`

const dropExpiredRollupsSQL = `DELETE FROM rollups WHERE rowid IN (SELECT rowid FROM rollups WHERE minute < ? LIMIT ?)`

const foldBoundSQL = `SELECT at FROM points WHERE at < ? ORDER BY at LIMIT 1 OFFSET ?`

const foldSQL = `
INSERT INTO rollups (bucket, series, minute, lowest, highest, total, samples)
SELECT bucket, series, ` + minuteOfAt + `, MIN(value), MAX(value), SUM(value), COUNT(*)
FROM points INDEXED BY points_at WHERE at < ?
GROUP BY bucket, series, ` + minuteOfAt + `
ON CONFLICT (bucket, series, minute) DO UPDATE SET
	lowest = MIN(lowest, excluded.lowest),
	highest = MAX(highest, excluded.highest),
	total = total + excluded.total,
	samples = samples + excluded.samples`

const dropFoldedPointsSQL = `DELETE FROM points WHERE at < ?`

const pointsOverCapSQL = `SELECT bucket, series FROM points GROUP BY bucket, series HAVING COUNT(*) > ?`

const rollupsOverCapSQL = `SELECT bucket, series FROM rollups GROUP BY bucket, series HAVING COUNT(*) > ?`

const trimRollupsBatchSQL = `
DELETE FROM rollups WHERE rowid IN (
	SELECT rowid FROM rollups
	WHERE bucket = ? AND series = ?
	ORDER BY minute DESC
	LIMIT ? OFFSET ?
)`

type Pruner struct {
	db        *sql.DB
	rowCap    int
	retention time.Duration
	now       clock.Func
	newTicker clock.TickerFunc
}

func (d *Pruner) RunPruner(ctx context.Context) {
	d.logPrune(ctx)
	ticks, stop := d.newTicker(pruneInterval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			d.logPrune(ctx)
		}
	}
}

func (d *Pruner) logPrune(ctx context.Context) {
	if err := d.Prune(ctx); err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "history.prune_failed", logging.KeyError, err)
	}
}

func (d *Pruner) Prune(ctx context.Context) error {
	now := d.now()
	expired := now.Add(-d.retention).UnixMilli()
	if err := d.deleteInBatches(ctx, dropExpiredPointsSQL, expired); err != nil {
		return fmt.Errorf("drop expired points: %w", err)
	}
	if err := d.foldRawBefore(ctx, now.Add(-RawRetention).UnixMilli()); err != nil {
		return fmt.Errorf("fold raw points into rollups: %w", err)
	}
	if err := d.deleteInBatches(ctx, dropExpiredRollupsSQL, expired); err != nil {
		return fmt.Errorf("drop expired rollups: %w", err)
	}
	if err := d.trimOverCap(ctx, pointsOverCapSQL, trimPointsBatchSQL); err != nil {
		return fmt.Errorf("trim points: %w", err)
	}
	if err := d.trimOverCap(ctx, rollupsOverCapSQL, trimRollupsBatchSQL); err != nil {
		return fmt.Errorf("trim rollups: %w", err)
	}
	return nil
}

func (d *Pruner) deleteInBatches(ctx context.Context, statement string, cutoffMillis int64) error {
	for {
		deleted, err := d.deleteBatch(ctx, statement, cutoffMillis)
		if err != nil || deleted < PruneBatch {
			return err
		}
	}
}

func (d *Pruner) deleteBatch(ctx context.Context, statement string, cutoffMillis int64) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	result, err := d.db.ExecContext(ctx, statement, cutoffMillis, PruneBatch)
	if err != nil {
		return 0, fmt.Errorf("history delete batch: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("history rows affected: %w", err)
	}
	return affected, nil
}

func (d *Pruner) foldRawBefore(ctx context.Context, cutoffMillis int64) error {
	for {
		folded, err := d.foldBatch(ctx, cutoffMillis)
		if err != nil || folded < PruneBatch {
			return err
		}
	}
}

func (d *Pruner) foldBatch(ctx context.Context, cutoffMillis int64) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("history fold batch: %w", err)
	}
	folded, err := foldOldest(ctx, tx, cutoffMillis)
	if err != nil {
		return 0, errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("history fold commit: %w", err)
	}
	return folded, nil
}

func foldOldest(ctx context.Context, tx *sql.Tx, cutoffMillis int64) (int64, error) {
	bound, err := foldBound(ctx, tx, cutoffMillis)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, foldSQL, bound); err != nil {
		return 0, fmt.Errorf("history fold oldest: %w", err)
	}
	result, err := tx.ExecContext(ctx, dropFoldedPointsSQL, bound)
	if err != nil {
		return 0, fmt.Errorf("history fold oldest: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("history rows affected: %w", err)
	}
	return affected, nil
}

func foldBound(ctx context.Context, tx *sql.Tx, cutoffMillis int64) (int64, error) {
	var lastInBatch int64
	err := tx.QueryRowContext(ctx, foldBoundSQL, cutoffMillis, PruneBatch-1).Scan(&lastInBatch)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return cutoffMillis, nil
	case err != nil:
		return 0, fmt.Errorf("history fold bound: %w", err)
	}
	return lastInBatch + 1, nil
}

type seriesKey struct {
	bucket string
	series string
}

func (d *Pruner) trimOverCap(ctx context.Context, overCapSQL, trimBatchSQL string) error {
	overCap, err := d.seriesOverCap(ctx, overCapSQL)
	if err != nil {
		return err
	}
	for _, key := range overCap {
		if err := d.trimSeriesOverCap(ctx, trimBatchSQL, key); err != nil {
			return fmt.Errorf("trim %s/%s: %w", key.bucket, key.series, err)
		}
	}
	return nil
}

func (d *Pruner) trimSeriesOverCap(ctx context.Context, trimBatchSQL string, key seriesKey) error {
	for {
		trimmed, err := d.trimBatch(ctx, trimBatchSQL, key)
		if err != nil || trimmed < PruneBatch {
			return err
		}
	}
}

func (d *Pruner) trimBatch(ctx context.Context, trimBatchSQL string, key seriesKey) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	result, err := d.db.ExecContext(ctx, trimBatchSQL, key.bucket, key.series, PruneBatch, d.rowCap)
	if err != nil {
		return 0, fmt.Errorf("history trim batch: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("history rows affected: %w", err)
	}
	return affected, nil
}

func (d *Pruner) seriesOverCap(ctx context.Context, overCapSQL string) ([]seriesKey, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	rows, err := d.db.QueryContext(ctx, overCapSQL, d.rowCap)
	if err != nil {
		return nil, fmt.Errorf("find series over cap: %w", err)
	}
	return scanAll(rows, func(rows *sql.Rows) (seriesKey, error) {
		var key seriesKey
		err := rows.Scan(&key.bucket, &key.series)
		if err != nil {
			return seriesKey{}, fmt.Errorf("history series over cap: %w", err)
		}
		return key, nil
	})
}
