package persistence

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/database"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.OpenClientEventStore = (*PostgresOpenClientEventStore)(nil)

type PostgresOpenClientEventStore struct {
	pool *pgxpool.Pool
}

func NewPostgresOpenClientEventStore(pool *pgxpool.Pool) *PostgresOpenClientEventStore {
	if pool == nil {
		panic("persistence.NewPostgresOpenClientEventStore: a pool is required")
	}
	return &PostgresOpenClientEventStore{pool: pool}
}

const appendOpenClientEventSQL = `INSERT INTO open_client_events
		(event_type, event_id, correlation_id, client_occurred_at, payload, occurred_at, platform, app_version)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	ON CONFLICT (event_id) DO NOTHING`

func (s *PostgresOpenClientEventStore) Append(ctx context.Context, event domain.OpenClientEvent) error {
	payload := event.Payload
	if payload == nil {
		payload = domain.Payload{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal open client event payload: %w", err)
	}
	eventID, err := uuid.Parse(string(event.EventId))
	if err != nil {
		return fmt.Errorf("parse open client event id: %w", err)
	}
	var correlationID *string
	if event.CorrelationId != "" {
		raw := string(event.CorrelationId)
		correlationID = &raw
	}
	var clientOccurredAt *time.Time
	if !event.ClientOccurredAt.IsZero() {
		t := event.ClientOccurredAt.UTC()
		clientOccurredAt = &t
	}
	if _, err := s.pool.Exec(ctx, appendOpenClientEventSQL,
		string(event.Type), eventID, correlationID, clientOccurredAt, string(payloadJSON),
		event.OccurredAt.UTC(), event.Platform, event.AppVersion,
	); err != nil {
		return database.WrapUnreadable("append open client event", domain.ErrClientEventsUnavailable, err)
	}
	return nil
}

const pruneOpenClientEventsSQL = `DELETE FROM open_client_events WHERE occurred_at < $1`

func (s *PostgresOpenClientEventStore) Prune(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, pruneOpenClientEventsSQL, now.UTC().Add(-domain.OpenEventRetention))
	if err != nil {
		return 0, database.WrapUnreadable("prune open client events", domain.ErrClientEventsUnavailable, err)
	}
	return tag.RowsAffected(), nil
}
