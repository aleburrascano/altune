package service

import (
	"altune/api/overseer/internal/domain"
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
	AdminPgHealth(ctx context.Context) (domain.PostgresHealth, error)
}

type PostgresBucket struct {
	domain.Inert
	reader postgresReader
	series domain.Series
	now    clock.Func

	mu      sync.RWMutex
	last    *domain.PostgresHealth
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
	return &PostgresBucket{reader: reader, series: domain.DiscardSeries{}, now: deps.Now}
}

func (b *PostgresBucket) Meta() domain.Meta {
	return domain.Meta{ID: postgresBucketID, Title: "Postgres"}
}

func (b *PostgresBucket) UseSeries(s domain.Series) { b.series = s }

func (b *PostgresBucket) KeySeries() string { return seriesPostgresWAL }

func (b *PostgresBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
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
	b.series.Record(ctx, postgresBucketID, seriesPostgresWAL, domain.Point{At: at, Value: float64(health.WALBytes)})
	b.series.Record(ctx, postgresBucketID, seriesPostgresReady, domain.Point{At: at, Value: float64(health.ArchiveReady)})
	return nil, nil
}

func (b *PostgresBucket) Store(context.Context, []domain.Signal) {}

func (b *PostgresBucket) markStale(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stale = true
	b.reason = domain.Classify(err)
}

type PostgresData struct {
	Health *domain.PostgresHealth
	Stale  bool
}

func (b *PostgresBucket) Snapshot() domain.Snapshot {
	b.mu.RLock()
	last, stale, reason, updated := b.last, b.stale, b.reason, b.updated
	b.mu.RUnlock()
	severity, headline := postgresGrade(last)
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     domain.StaleState(stale, last != nil),
		Reason:    reason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      PostgresData{Health: last, Stale: stale},
	}
}

func postgresGrade(h *domain.PostgresHealth) (domain.Severity, string) {
	if h == nil {
		return domain.SeverityOK, "no postgres reading yet"
	}
	if !h.Enabled {
		return domain.SeverityOK, "postgres monitor off on this go-api"
	}
	archiver := "ok"
	if h.ArchiverFailing {
		archiver = "failing"
	}
	headline := fmt.Sprintf("pg_wal %d MiB · %d segments waiting · archiver %s",
		h.WALBytes/postgresBytesPerMiB, h.ArchiveReady, archiver)
	switch {
	case h.Breached(domain.PostgresBreachArchiverFailing), h.Breached(domain.PostgresBreachWALSize):
		return domain.SeverityCritical, headline
	case h.Breached(domain.PostgresBreachArchiveBacklog):
		return domain.SeverityWarn, headline
	default:
		return domain.SeverityOK, headline
	}
}

type postgresNullReader struct{}

func (postgresNullReader) AdminPgHealth(context.Context) (domain.PostgresHealth, error) {
	return domain.PostgresHealth{}, &domain.SourceDownError{Op: "GET /observe/postgres", Err: errPostgresUnconfigured}
}

func (PostgresData) IsBucketData() {}
