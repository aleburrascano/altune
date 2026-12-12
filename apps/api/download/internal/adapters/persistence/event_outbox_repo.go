package persistence

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/correlation"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresEventOutbox struct {
	pool *pgxpool.Pool
}

var _ ports.EventOutbox = (*PostgresEventOutbox)(nil)

func NewPostgresEventOutbox(pool *pgxpool.Pool) *PostgresEventOutbox {
	return &PostgresEventOutbox{pool: pool}
}

const stageEventsSQL = `
INSERT INTO download_event_outbox (event_id, user_id, track_id, name, subject, correlation, fields, occurred_at, retry_at)
SELECT e::uuid, u::uuid, t::uuid, n, s, c, f::jsonb, o, o
FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::timestamptz[]) AS x(e, u, t, n, s, c, f, o)
ON CONFLICT (event_id) DO NOTHING`

func (o *PostgresEventOutbox) Stage(events []domain.PipelineEvent) database.TxWork {
	return func(ctx context.Context, tx pgx.Tx) error {
		if len(events) == 0 {
			return nil
		}
		rows, err := stagedColumns(events)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, stageEventsSQL, rows.eventIDs, rows.userIDs, rows.trackIDs, rows.names,
			rows.subjects, rows.correlations, rows.fields, rows.occurredAt); err != nil {
			return fmt.Errorf("stage pipeline events: %w", err)
		}
		return nil
	}
}

type stagedRows struct {
	eventIDs, userIDs, trackIDs, names, subjects, correlations, fields []string
	occurredAt                                                         []time.Time
}

func stagedColumns(events []domain.PipelineEvent) (stagedRows, error) {
	var rows stagedRows
	for _, event := range events {
		if event.Fields == nil {
			event.Fields = domain.PipelineFields{}
		}
		fields, err := json.Marshal(event.Fields)
		if err != nil {
			return stagedRows{}, fmt.Errorf("encode the fields of pipeline event %s: %w", event.Name, err)
		}
		rows.eventIDs = append(rows.eventIDs, event.EventID())
		rows.userIDs = append(rows.userIDs, event.UserID.UUID().String())
		rows.trackIDs = append(rows.trackIDs, event.TrackID.String())
		rows.names = append(rows.names, string(event.Name))
		rows.subjects = append(rows.subjects, event.Subject)
		rows.correlations = append(rows.correlations, event.Correlation.String())
		rows.fields = append(rows.fields, string(fields))
		rows.occurredAt = append(rows.occurredAt, event.OccurredAt.UTC())
	}
	return rows, nil
}

const dueEventsSQL = `
SELECT user_id, track_id, name, subject, correlation, fields, occurred_at, attempts
FROM download_event_outbox
WHERE sent_at IS NULL AND retry_at <= $1
ORDER BY retry_at, occurred_at
LIMIT $2`

func (o *PostgresEventOutbox) Due(ctx context.Context, now time.Time, limit int) ([]domain.OutboxEvent, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	rows, err := o.pool.Query(ctx, dueEventsSQL, now.UTC(), limit)
	if err != nil {
		return nil, fmt.Errorf("find due pipeline events: %w", err)
	}
	due, err := pgx.CollectRows(rows, scanOutboxEvent)
	if err != nil {
		return nil, fmt.Errorf("read due pipeline events: %w", err)
	}
	return due, nil
}

func scanOutboxEvent(row pgx.CollectableRow) (domain.OutboxEvent, error) {
	var (
		userID, trackID uuid.UUID
		name            string
		correlationText string
		fields          []byte
		event           domain.OutboxEvent
	)
	if err := row.Scan(&userID, &trackID, &name, &event.Subject, &correlationText, &fields, &event.OccurredAt, &event.Attempts); err != nil {
		return domain.OutboxEvent{}, fmt.Errorf("scan pipeline event: %w", err)
	}
	if err := json.Unmarshal(fields, &event.Fields); err != nil {
		return domain.OutboxEvent{}, fmt.Errorf("decode the fields of pipeline event %s: %w", name, err)
	}
	event.UserID, event.TrackID = ids.NewUserId(userID), ids.TrackIdFromUUID(trackID)
	event.Name, event.Correlation = domain.PipelineEventName(name), correlation.Lenient(correlationText)
	return event, nil
}

const markEventsSentSQL = `
UPDATE download_event_outbox SET sent_at = $2
WHERE event_id = ANY($1::uuid[]) AND sent_at IS NULL`

func (o *PostgresEventOutbox) MarkSent(ctx context.Context, eventIDs []string, now time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	if _, err := o.pool.Exec(ctx, markEventsSentSQL, eventIDs, now.UTC()); err != nil {
		return fmt.Errorf("mark pipeline events sent: %w", err)
	}
	return nil
}

const deferEventSQL = `
UPDATE download_event_outbox SET attempts = attempts + 1, retry_at = $2
WHERE event_id = $1 AND sent_at IS NULL`

func (o *PostgresEventOutbox) Defer(ctx context.Context, eventID string, until time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	if _, err := o.pool.Exec(ctx, deferEventSQL, eventID, until.UTC()); err != nil {
		return fmt.Errorf("defer pipeline event: %w", err)
	}
	return nil
}

const pruneSentEventsSQL = `
DELETE FROM download_event_outbox
WHERE event_id IN (
	SELECT event_id FROM download_event_outbox
	WHERE sent_at < $1
	LIMIT $2)`

func (o *PostgresEventOutbox) Prune(ctx context.Context, now time.Time) (int64, error) {
	pruned, err := pruneInBatches(ctx, o.pool, pruneSentEventsSQL, now.UTC().Add(-domain.EventOutboxRetention))
	if err != nil {
		return pruned, fmt.Errorf("prune sent pipeline events: %w", err)
	}
	return pruned, nil
}
