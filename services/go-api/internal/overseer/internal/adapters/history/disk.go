package history

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/logging"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
)

const (
	DefaultCap       = 20000
	DefaultRetention = 7 * 24 * time.Hour
	RawRetention     = 24 * time.Hour
)

const (
	opTimeout     = 5 * time.Second
	schemaTimeout = opTimeout
	checkTimeout  = time.Minute
)

const schema = `
CREATE TABLE IF NOT EXISTS points (
	bucket TEXT NOT NULL,
	series TEXT NOT NULL,
	at INTEGER NOT NULL,
	value REAL NOT NULL
);
CREATE INDEX IF NOT EXISTS points_bucket_series_at ON points (bucket, series, at);
CREATE INDEX IF NOT EXISTS points_at ON points (at);
CREATE TABLE IF NOT EXISTS rollups (
	bucket TEXT NOT NULL,
	series TEXT NOT NULL,
	minute INTEGER NOT NULL,
	lowest REAL NOT NULL,
	highest REAL NOT NULL,
	total REAL NOT NULL,
	samples INTEGER NOT NULL CHECK (samples > 0)
);
CREATE UNIQUE INDEX IF NOT EXISTS rollups_bucket_series_minute ON rollups (bucket, series, minute);
CREATE INDEX IF NOT EXISTS rollups_minute ON rollups (minute);
`

const querySQL = `
SELECT minute AS at, -1 AS seq, total / samples AS value FROM rollups
WHERE bucket = ?1 AND series = ?2 AND minute >= ?3 AND minute <= ?4
UNION ALL
SELECT at, rowid, value FROM points
WHERE bucket = ?1 AND series = ?2 AND at >= ?3 AND at <= ?4
ORDER BY at, seq`

const tailSQL = `
SELECT minute AS at, -1 AS seq, total / samples AS value FROM rollups
WHERE bucket = ?1 AND series = ?2 AND minute >= ?3 AND minute <= ?4
UNION ALL
SELECT at, rowid, value FROM points
WHERE bucket = ?1 AND series = ?2 AND at >= ?3 AND at <= ?4
ORDER BY at DESC, seq DESC
LIMIT ?5`

const minutesSQL = `
SELECT minute, MIN(lowest), MAX(highest), SUM(total) / SUM(samples) FROM (
	SELECT minute, lowest, highest, total, samples FROM rollups
	WHERE bucket = ?1 AND series = ?2 AND minute >= ?3 AND minute <= ?4
	UNION ALL
	SELECT ` + minuteOfAt + `, MIN(value), MAX(value), SUM(value), COUNT(*) FROM points
	WHERE bucket = ?1 AND series = ?2 AND at >= ?3 AND at <= ?4
	GROUP BY ` + minuteOfAt + `
)
GROUP BY minute
ORDER BY minute`

const namesSQL = `
SELECT series FROM points WHERE bucket = ?1
UNION
SELECT series FROM rollups WHERE bucket = ?1
ORDER BY series`

const trimPointsSQL = `
DELETE FROM points WHERE rowid IN (
	SELECT rowid FROM points
	WHERE bucket = ? AND series = ?
	ORDER BY at DESC, rowid DESC
	LIMIT -1 OFFSET ?
)`

const trimPointsBatchSQL = `
DELETE FROM points WHERE rowid IN (
	SELECT rowid FROM points
	WHERE bucket = ? AND series = ?
	ORDER BY at DESC, rowid DESC
	LIMIT ? OFFSET ?
)`

var errNonFinite = errors.New("history: point value is not a finite number")

type Option func(*Disk)

func WithCap(rows int) Option {
	return func(d *Disk) {
		if rows > 0 {
			d.rowCap = rows
		}
	}
}

func WithRetention(age time.Duration) Option {
	return func(d *Disk) {
		if age > 0 {
			d.retention = age
		}
	}
}

func WithSchemaTimeout(timeout time.Duration) Option {
	return func(d *Disk) {
		if timeout > 0 {
			d.schemaTimeout = timeout
		}
	}
}

func WithCheckTimeout(timeout time.Duration) Option {
	return func(d *Disk) { d.checkTimeout = timeout }
}

type Disk struct {
	db            *sql.DB
	checkTimeout  time.Duration
	schemaTimeout time.Duration
	rowCap        int
	retention     time.Duration
	now           clock.Func
	newTicker     clock.TickerFunc
	writeFailing  atomic.Bool
}

func OpenStore(ctx context.Context, path string, now clock.Func, newTicker clock.TickerFunc, opts ...Option) (*Disk, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	d := &Disk{db: db, checkTimeout: checkTimeout, schemaTimeout: schemaTimeout, rowCap: DefaultCap, retention: DefaultRetention, now: now, newTicker: newTicker}
	for _, opt := range opts {
		opt(d)
	}
	if err := d.prepare(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return d, nil
}

func (d *Disk) prepare(ctx context.Context) error {
	if err := d.checkIntegrity(ctx); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, d.schemaTimeout)
	defer cancel()
	if _, err := d.db.ExecContext(ctx, schema+signalsSchema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	return nil
}

func (d *Disk) checkIntegrity(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, d.checkTimeout)
	defer cancel()
	var verdict string
	err := d.db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&verdict)
	switch {
	case err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded):
		slog.WarnContext(ctx, "history.integrity_check_timed_out", "timeout", d.checkTimeout)
		return nil
	case err != nil:
		return fmt.Errorf("integrity check: %w", err)
	case verdict != "ok":
		return fmt.Errorf("integrity check: %s", verdict)
	}
	return nil
}

func (d *Disk) Record(ctx context.Context, bucket, series string, p domain.Point) {
	d.noteWrite(ctx, bucket, series, d.insert(ctx, bucket, series, p))
}

func (d *Disk) insert(ctx context.Context, bucket, series string, p domain.Point) error {
	if math.IsNaN(p.Value) || math.IsInf(p.Value, 0) {
		return errNonFinite
	}
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("history insert: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO points (bucket, series, at, value) VALUES (?, ?, ?, ?)",
		bucket, series, p.At.UnixMilli(), p.Value); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if _, err := tx.ExecContext(ctx, trimPointsSQL, bucket, series, d.rowCap); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("history insert commit: %w", err)
	}
	return nil
}

func (d *Disk) noteWrite(ctx context.Context, bucket, series string, err error) {
	if err == nil {
		if d.writeFailing.CompareAndSwap(true, false) {
			slog.InfoContext(ctx, "history.write_recovered", "bucket", bucket, "series", series)
		}
		return
	}
	if d.writeFailing.CompareAndSwap(false, true) {
		slog.WarnContext(ctx, "history.write_failed", "bucket", bucket, "series", series, logging.KeyError, err)
	}
}

func (d *Disk) Query(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Point, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	rows, err := d.db.QueryContext(ctx, querySQL, bucket, series, from.UnixMilli(), to.UnixMilli())
	if err != nil {
		return nil, fmt.Errorf("history query: %w", err)
	}
	return scanAll(rows, func(rows *sql.Rows) (domain.Point, error) {
		var atMillis, seq int64
		var value float64
		err := rows.Scan(&atMillis, &seq, &value)
		if err != nil {
			return domain.Point{}, fmt.Errorf("history query: %w", err)
		}
		return domain.Point{At: time.UnixMilli(atMillis).UTC(), Value: value}, nil
	})
}

func (d *Disk) Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]domain.Point, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	rows, err := d.db.QueryContext(ctx, tailSQL, bucket, series, from.UnixMilli(), to.UnixMilli(), limit)
	if err != nil {
		return nil, fmt.Errorf("history tail: %w", err)
	}
	points, err := scanAll(rows, func(rows *sql.Rows) (domain.Point, error) {
		var atMillis, seq int64
		var value float64
		err := rows.Scan(&atMillis, &seq, &value)
		if err != nil {
			return domain.Point{}, fmt.Errorf("history tail: %w", err)
		}
		return domain.Point{At: time.UnixMilli(atMillis).UTC(), Value: value}, nil
	})
	if err != nil {
		return nil, err
	}
	slices.Reverse(points)
	return points, nil
}

func (d *Disk) Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Minute, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	rows, err := d.db.QueryContext(ctx, minutesSQL, bucket, series, from.Truncate(time.Minute).UnixMilli(), to.UnixMilli())
	if err != nil {
		return nil, fmt.Errorf("history minutes: %w", err)
	}
	return scanAll(rows, func(rows *sql.Rows) (domain.Minute, error) {
		var minuteMillis int64
		var minute domain.Minute
		err := rows.Scan(&minuteMillis, &minute.Min, &minute.Max, &minute.Avg)
		minute.At = time.UnixMilli(minuteMillis).UTC()
		if err != nil {
			return domain.Minute{}, fmt.Errorf("history minutes: %w", err)
		}
		return minute, nil
	})
}

func (d *Disk) Names(ctx context.Context, bucket string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	rows, err := d.db.QueryContext(ctx, namesSQL, bucket)
	if err != nil {
		return nil, fmt.Errorf("history names: %w", err)
	}
	return scanAll(rows, func(rows *sql.Rows) (string, error) {
		var name string
		err := rows.Scan(&name)
		if err != nil {
			return "", fmt.Errorf("history names: %w", err)
		}
		return name, nil
	})
}

func scanAll[T any](rows *sql.Rows, scanOne func(*sql.Rows) (T, error)) (scanned []T, err error) {
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		value, err := scanOne(rows)
		if err != nil {
			return nil, err
		}
		scanned = append(scanned, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("history scan rows: %w", err)
	}
	return scanned, nil
}

func (d *Disk) Close() error {
	if err := d.db.Close(); err != nil {
		return fmt.Errorf("history close: %w", err)
	}
	return nil
}
