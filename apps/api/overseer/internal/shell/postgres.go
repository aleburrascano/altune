package shell

import (
	"altune/api/overseer/internal/core"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	postgresBucketID    = "postgres"
	seriesPostgresWAL   = "wal_bytes"
	seriesPostgresReady = "archive_ready"
	postgresBytesPerMiB = 1 << 20
)

var errPostgresUnconfigured = errors.New("postgres: go-api not configured")

type postgresReader interface {
	AdminPgHealth(ctx context.Context) (core.PostgresHealth, error)
}

type PostgresBucket struct {
	core.Inert
	reader postgresReader
	series core.Series
	now    clock.Func

	mu      sync.RWMutex
	last    *core.PostgresHealth
	stale   bool
	reason  string
	updated time.Time
}

type PostgresDeps struct {
	Reader postgresReader
	Now    clock.Func
}

func NewPostgresBucket(deps PostgresDeps) *PostgresBucket {
	reader := deps.Reader
	if reader == nil {
		reader = postgresNullReader{}
	}
	return &PostgresBucket{reader: reader, series: core.DiscardSeries{}, now: deps.Now}
}

func (b *PostgresBucket) Meta() core.Meta {
	return core.Meta{ID: postgresBucketID, Title: "Postgres"}
}

func (b *PostgresBucket) UseSeries(s core.Series) { b.series = s }

func (b *PostgresBucket) KeySeries() string { return seriesPostgresWAL }

func (b *PostgresBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	health, err := b.reader.AdminPgHealth(ctx)
	if err != nil {
		b.markStale(err)
		return nil, fmt.Errorf("postgres: health unreachable: %w", err)
	}
	at := b.now().UTC()
	b.mu.Lock()
	b.last, b.stale, b.reason, b.updated = &health, false, "", at
	b.mu.Unlock()
	if !health.Enabled {
		return nil, nil
	}
	b.series.Record(ctx, postgresBucketID, seriesPostgresWAL, core.Point{At: at, Value: float64(health.WALBytes)})
	b.series.Record(ctx, postgresBucketID, seriesPostgresReady, core.Point{At: at, Value: float64(health.ArchiveReady)})
	return nil, nil
}

func (b *PostgresBucket) Store(context.Context, []core.Signal) {}

func (b *PostgresBucket) markStale(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stale = true
	b.reason = core.Classify(err)
}

type PostgresData struct {
	Health *core.PostgresHealth
	Stale  bool
}

func (b *PostgresBucket) Snapshot() core.Snapshot {
	b.mu.RLock()
	last, stale, reason, updated := b.last, b.stale, b.reason, b.updated
	b.mu.RUnlock()
	severity, headline := postgresGrade(last)
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     core.StaleState(stale, last != nil),
		Reason:    reason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      PostgresData{Health: last, Stale: stale},
	}
}

func postgresGrade(h *core.PostgresHealth) (core.Severity, string) {
	if h == nil {
		return core.SeverityOK, "no postgres reading yet"
	}
	if !h.Enabled {
		return core.SeverityOK, "postgres monitor off on this go-api"
	}
	archiver := "ok"
	if h.ArchiverFailing {
		archiver = "failing"
	}
	headline := fmt.Sprintf("pg_wal %d MiB · %d segments waiting · archiver %s",
		h.WALBytes/postgresBytesPerMiB, h.ArchiveReady, archiver)
	switch {
	case h.Breached(core.PostgresBreachArchiverFailing), h.Breached(core.PostgresBreachWALSize):
		return core.SeverityCritical, headline
	case h.Breached(core.PostgresBreachArchiveBacklog):
		return core.SeverityWarn, headline
	default:
		return core.SeverityOK, headline
	}
}

type postgresNullReader struct{}

func (postgresNullReader) AdminPgHealth(context.Context) (core.PostgresHealth, error) {
	return core.PostgresHealth{}, &core.SourceDownError{Op: "GET /observe/postgres", Err: errPostgresUnconfigured}
}

func (PostgresData) IsBucketData() {}
