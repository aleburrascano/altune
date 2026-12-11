package persistence

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	_ ports.ClientEventStore   = (*PostgresClientEventStore)(nil)
	_ ports.ClientHealthReader = (*PostgresClientEventStore)(nil)
)

type PostgresClientEventStore struct {
	pool *pgxpool.Pool
}

func NewPostgresClientEventStore(pool *pgxpool.Pool) *PostgresClientEventStore {
	if pool == nil {
		panic("persistence.NewPostgresClientEventStore: a pool is required")
	}
	return &PostgresClientEventStore{pool: pool}
}

const appendClientEventSQL = `INSERT INTO client_events
		(user_id, event_type, event_id, correlation_id, client_occurred_at, payload, occurred_at, platform, app_version)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	ON CONFLICT (user_id, event_id) WHERE event_id IS NOT NULL DO NOTHING`

func (s *PostgresClientEventStore) Append(ctx context.Context, event domain.ClientEvent) error {
	payload := event.Payload
	if payload == nil {
		payload = domain.Payload{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal client event payload: %w", err)
	}

	var eventID *uuid.UUID
	id, parseErr := uuid.Parse(string(event.EventId))
	switch {
	case event.EventId == "":
	case parseErr != nil:
		return fmt.Errorf("parse client event id: %w", parseErr)
	default:
		eventID = &id
	}
	var correlationID *string
	if !event.CorrelationId.IsZero() {
		raw := event.CorrelationId.String()
		correlationID = &raw
	}
	var clientOccurredAt *time.Time
	if !event.ClientOccurredAt.IsZero() {
		t := event.ClientOccurredAt.UTC()
		clientOccurredAt = &t
	}

	if _, err := s.pool.Exec(ctx, appendClientEventSQL,
		event.UserId.UUID(), string(event.Type), eventID, correlationID, clientOccurredAt, string(payloadJSON), event.OccurredAt.UTC(),
		nullIfEmpty(event.Platform), nullIfEmpty(event.AppVersion),
	); err != nil {
		return database.WrapUnreadable("append client event", domain.ErrClientEventsUnavailable, err)
	}
	return nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

const healthTotalsSQL = `SELECT k.key, COALESCE(SUM(LEAST(GREATEST(FLOOR((e.payload->>k.key)::numeric), 0), $5)), 0)::bigint
	FROM client_events e
	CROSS JOIN unnest($1::text[]) AS k(key)
	WHERE e.event_type = $2
		AND e.occurred_at >= $3
		AND e.occurred_at < $4
		AND jsonb_typeof(e.payload->k.key) = 'number'
	GROUP BY k.key`

func (s *PostgresClientEventStore) HealthTotals(ctx context.Context, eventType domain.ClientEventType, keys []string, since, until time.Time) (map[string]uint64, error) {
	rows, err := s.pool.Query(ctx, healthTotalsSQL, keys, string(eventType), since.UTC(), until.UTC(), domain.MaxHealthCountPerEvent)
	if err != nil {
		return nil, database.WrapUnreadable("sum client event health", domain.ErrClientEventsUnavailable, err)
	}
	defer rows.Close()
	totals := make(map[string]uint64, len(keys))
	for rows.Next() {
		var key string
		var total int64
		if err := rows.Scan(&key, &total); err != nil {
			return nil, database.WrapUnreadable("scan client event health", domain.ErrClientEventsUnavailable, err)
		}
		totals[key] = uint64(max(total, 0))
	}
	if err := rows.Err(); err != nil {
		return nil, database.WrapUnreadable("read client event health", domain.ErrClientEventsUnavailable, err)
	}
	return totals, nil
}

const pruneClientEventsSQL = `DELETE FROM client_events WHERE occurred_at < $1`

func (s *PostgresClientEventStore) Prune(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, pruneClientEventsSQL, now.UTC().Add(-domain.ClientEventRetention))
	if err != nil {
		return 0, database.WrapUnreadable("prune client events", domain.ErrClientEventsUnavailable, err)
	}
	return tag.RowsAffected(), nil
}

const eraseClientEventsOfDeletedIdentitiesSQL = `
	DELETE FROM client_events e
	WHERE EXISTS (SELECT 1 FROM auth_user_ids)
	  AND e.user_id <> $1
	  AND NOT EXISTS (SELECT 1 FROM auth_user_ids u WHERE u.id = e.user_id)`

func (s *PostgresClientEventStore) EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, eraseClientEventsOfDeletedIdentitiesSQL, ids.SystemUserId().UUID())
	if err != nil {
		return 0, database.WrapUnreadable("erase client events of deleted identities", domain.ErrClientEventsUnavailable, err)
	}
	return tag.RowsAffected(), nil
}
