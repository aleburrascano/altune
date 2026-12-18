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

var _ ports.ClientEventStore = (*PostgresClientEventStore)(nil)

type PostgresClientEventStore struct {
	pool *pgxpool.Pool
}

func NewPostgresClientEventStore(pool *pgxpool.Pool) *PostgresClientEventStore {
	if pool == nil {
		panic("persistence.NewPostgresClientEventStore: a pool is required")
	}
	return &PostgresClientEventStore{pool: pool}
}

const appendClientEventsSQL = `INSERT INTO client_events
		(user_id, event_type, event_id, correlation_id, client_occurred_at, payload, occurred_at, platform, app_version)
	SELECT user_id, event_type, event_id, correlation_id, client_occurred_at, payload::jsonb, occurred_at, platform, app_version
	FROM unnest($1::uuid[], $2::text[], $3::uuid[], $4::text[], $5::timestamptz[], $6::text[], $7::timestamptz[], $8::text[], $9::text[])
		AS e(user_id, event_type, event_id, correlation_id, client_occurred_at, payload, occurred_at, platform, app_version)
	ON CONFLICT (user_id, event_id) WHERE event_id IS NOT NULL DO NOTHING`

type clientEventColumns struct {
	userIDs           []uuid.UUID
	types             []string
	eventIDs          []*uuid.UUID
	correlationIDs    []*string
	clientOccurredAts []*time.Time
	payloads          []string
	occurredAts       []time.Time
	platforms         []*string
	appVersions       []*string
}

func (c *clientEventColumns) add(event domain.ClientEvent) error {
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
	var clientOccurredAt *time.Time
	if !event.ClientOccurredAt.IsZero() {
		t := event.ClientOccurredAt.UTC()
		clientOccurredAt = &t
	}
	c.userIDs = append(c.userIDs, event.UserId.UUID())
	c.types = append(c.types, string(event.Type))
	c.eventIDs = append(c.eventIDs, eventID)
	c.correlationIDs = append(c.correlationIDs, nullIfEmpty(event.CorrelationId.String()))
	c.clientOccurredAts = append(c.clientOccurredAts, clientOccurredAt)
	c.payloads = append(c.payloads, string(payloadJSON))
	c.occurredAts = append(c.occurredAts, event.OccurredAt.UTC())
	c.platforms = append(c.platforms, nullIfEmpty(event.Platform))
	c.appVersions = append(c.appVersions, nullIfEmpty(event.AppVersion))
	return nil
}

func (s *PostgresClientEventStore) Append(ctx context.Context, events ...domain.ClientEvent) error {
	if len(events) == 0 {
		return nil
	}
	var cols clientEventColumns
	for _, event := range events {
		if err := cols.add(event); err != nil {
			return err
		}
	}
	if _, err := s.pool.Exec(ctx, appendClientEventsSQL,
		cols.userIDs, cols.types, cols.eventIDs, cols.correlationIDs, cols.clientOccurredAts, cols.payloads, cols.occurredAts,
		cols.platforms, cols.appVersions,
	); err != nil {
		return database.WrapUnreadable("append client events", domain.ErrClientEventsUnavailable, err)
	}
	return nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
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
