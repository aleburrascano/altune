package history

import (
	"altune/api/overseer/internal/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const signalsSchema = `
CREATE TABLE IF NOT EXISTS signals (
	seq INTEGER PRIMARY KEY AUTOINCREMENT,
	bucket TEXT NOT NULL,
	ring TEXT NOT NULL,
	at TEXT NOT NULL,
	kind TEXT NOT NULL,
	text TEXT NOT NULL,
	corr_id TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS signals_bucket_ring_seq ON signals (bucket, ring, seq);
`

const loadSignalsSQL = `
SELECT at, kind, text, corr_id FROM (
	SELECT seq, at, kind, text, corr_id FROM signals
	WHERE bucket = ?1 AND ring = ?2
	ORDER BY seq DESC
	LIMIT ?3
)
ORDER BY seq`

const trimSignalsSQL = `
DELETE FROM signals WHERE seq IN (
	SELECT seq FROM signals
	WHERE bucket = ? AND ring = ?
	ORDER BY seq DESC
	LIMIT -1 OFFSET ?
)`

type Signals struct {
	db         *sql.DB
	writeWatch *writeWatch
}

func (d *Signals) LoadSignals(ctx context.Context, bucket domain.BucketID, ring string, limit int) ([]domain.Signal, error) {
	rows, err := d.db.QueryContext(ctx, loadSignalsSQL, bucket, ring, max(limit, 0))
	if err != nil {
		return nil, fmt.Errorf("history load signals: %w", err)
	}
	return scanAll(rows, scanSignal)
}

func scanSignal(rows *sql.Rows) (domain.Signal, error) {
	var at string
	var s domain.Signal
	if err := rows.Scan(&at, &s.Kind, &s.Text, &s.CorrID); err != nil {
		return domain.Signal{}, fmt.Errorf("history scan signal: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return domain.Signal{}, fmt.Errorf("signal at %q: %w", at, err)
	}
	s.At = parsed
	return s, nil
}

func (d *Signals) AppendSignals(ctx context.Context, bucket domain.BucketID, ring string, capacity int, fresh []domain.Signal) {
	if len(fresh) == 0 {
		return
	}
	d.writeWatch.noteWrite(ctx, string(bucket), ring, d.appendSignals(ctx, string(bucket), ring, capacity, fresh))
}

func (d *Signals) appendSignals(ctx context.Context, bucket, ring string, capacity int, fresh []domain.Signal) error {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("history append signals: %w", err)
	}
	for _, s := range newest(fresh, capacity) {
		if _, err := tx.ExecContext(ctx, "INSERT INTO signals (bucket, ring, at, kind, text, corr_id) VALUES (?, ?, ?, ?, ?, ?)",
			bucket, ring, s.At.Format(time.RFC3339Nano), s.Kind, s.Text, s.CorrID); err != nil {
			return errors.Join(err, tx.Rollback())
		}
	}
	if _, err := tx.ExecContext(ctx, trimSignalsSQL, bucket, ring, capacity); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("history append signals commit: %w", err)
	}
	return nil
}

func newest(fresh []domain.Signal, capacity int) []domain.Signal {
	return fresh[len(fresh)-min(len(fresh), max(capacity, 0)):]
}
