package persistence

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxSLOQueryRows = 1000
	sloColumnPrefix = "good_"
)

var (
	_ ports.SLOStore = (*PostgresSLOStore)(nil)

	ErrUnknownSLOQuery = errors.New("slo store: the query id is not generated")
	ErrSLOQueryTooWide = errors.New("slo store: the query returned more platform and version rows than the bound")
)

type PostgresSLOStore struct {
	pool    *pgxpool.Pool
	queries map[domain.SLOQueryID]string
}

func NewPostgresSLOStore(pool *pgxpool.Pool) *PostgresSLOStore {
	if pool == nil {
		panic("persistence.NewPostgresSLOStore: a pool is required")
	}
	generated := domain.SLOQueries()
	byID := make(map[domain.SLOQueryID]string, len(generated))
	for _, q := range generated {
		byID[q.ID] = q.SQL
	}
	return &PostgresSLOStore{pool: pool, queries: byID}
}

func (s *PostgresSLOStore) RunQuery(ctx context.Context, id domain.SLOQueryID, since, until time.Time) ([]domain.SLOQueryRow, error) {
	sql, ok := s.queries[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownSLOQuery, id)
	}
	rows, err := s.pool.Query(ctx, sql, since, until)
	if err != nil {
		return nil, fmt.Errorf("run slo query %s: %w", id, err)
	}
	defer rows.Close()
	fields := rows.FieldDescriptions()
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Name)
	}
	var out []domain.SLOQueryRow
	for rows.Next() {
		if len(out) >= maxSLOQueryRows {
			return nil, fmt.Errorf("%w: %s", ErrSLOQueryTooWide, id)
		}
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("read slo query %s: %w", id, err)
		}
		out = append(out, sloRow(names, values))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read slo query %s: %w", id, err)
	}
	return out, nil
}

func sloRow(names []string, values []any) domain.SLOQueryRow {
	row := domain.SLOQueryRow{Good: map[string]uint64{}}
	for i, name := range names {
		switch {
		case name == "platform":
			row.Platform, _ = values[i].(string)
		case name == "app_version":
			row.AppVersion, _ = values[i].(string)
		case name == "total":
			row.Total = count(values[i])
		case strings.HasPrefix(name, sloColumnPrefix):
			row.Good[name] = count(values[i])
		}
	}
	return row
}

func count(v any) uint64 {
	n, _ := v.(int64)
	return uint64(max(n, 0))
}

func signed(n uint64) int64 {
	return int64(min(n, math.MaxInt64))
}

const upsertSLODailySQL = `INSERT INTO slo_daily (slo, day, platform, app_version, good, total)
	SELECT t.slo, $1::date, t.platform, t.app_version, t.good, t.total
	FROM unnest($2::text[], $3::text[], $4::text[], $5::bigint[], $6::bigint[]) AS t(slo, platform, app_version, good, total)
	ON CONFLICT (slo, day, platform, app_version) DO UPDATE SET good = EXCLUDED.good, total = EXCLUDED.total`

func (s *PostgresSLOStore) UpsertDaily(ctx context.Context, day time.Time, rows []domain.SLODailyRow) error {
	n := len(rows)
	slos, platforms, versions := make([]string, 0, n), make([]string, 0, n), make([]string, 0, n)
	good, total := make([]int64, 0, n), make([]int64, 0, n)
	for _, r := range rows {
		slos, platforms, versions = append(slos, r.SLO), append(platforms, r.Platform), append(versions, r.AppVersion)
		good, total = append(good, signed(min(r.Good, r.Total))), append(total, signed(r.Total))
	}
	if _, err := s.pool.Exec(ctx, upsertSLODailySQL, day.UTC().Format(time.DateOnly), slos, platforms, versions, good, total); err != nil {
		return fmt.Errorf("upsert slo_daily: %w", err)
	}
	return nil
}

const sloDailyTotalsSQL = `SELECT slo, sum(good)::bigint, sum(total)::bigint
	FROM slo_daily WHERE day >= $1::date AND day < $2::date GROUP BY slo`

func (s *PostgresSLOStore) DailyTotals(ctx context.Context, since, until time.Time) ([]domain.SLODailyTotal, error) {
	rows, err := s.pool.Query(ctx, sloDailyTotalsSQL, since.UTC().Format(time.DateOnly), until.UTC().Format(time.DateOnly))
	if err != nil {
		return nil, fmt.Errorf("read slo_daily: %w", err)
	}
	defer rows.Close()
	var out []domain.SLODailyTotal
	for rows.Next() {
		var t domain.SLODailyTotal
		var good, total int64
		if err := rows.Scan(&t.SLO, &good, &total); err != nil {
			return nil, fmt.Errorf("scan slo_daily: %w", err)
		}
		t.Good, t.Total = uint64(max(good, 0)), uint64(max(total, 0))
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read slo_daily: %w", err)
	}
	return out, nil
}
