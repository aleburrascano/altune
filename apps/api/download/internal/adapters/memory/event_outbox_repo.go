package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"context"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

const (
	longestEventName    = 64
	longestEventSubject = 512
	longestCorrelation  = 128
)

type outboxRow struct {
	event   core.PipelineEvent
	retryAt time.Time
	sentAt  time.Time
	tries   int
}

type EventOutbox struct {
	mu    sync.Mutex
	rows  map[core.PipelineEventID]*outboxRow
	order []core.PipelineEventID
}

var _ ports.EventOutbox = (*EventOutbox)(nil)

func NewEventOutbox() *EventOutbox {
	return &EventOutbox{rows: map[core.PipelineEventID]*outboxRow{}}
}

func (o *EventOutbox) Stage(events []core.PipelineEvent) database.Step {
	return database.StepOf(func(context.Context, pgx.Tx) error {
		o.mu.Lock()
		defer o.mu.Unlock()
		if slices.ContainsFunc(events, breaksEventRule) {
			return refusedRow("an event with no name, or with a text that is too long")
		}
		for _, event := range events {
			id := event.EventID()
			if _, seen := o.rows[id]; seen {
				continue
			}
			o.rows[id] = &outboxRow{event: event, retryAt: event.OccurredAt}
			o.order = append(o.order, id)
		}
		return nil
	})
}

func breaksEventRule(event core.PipelineEvent) bool {
	return event.Name == "" || utf8.RuneCountInString(string(event.Name)) > longestEventName ||
		utf8.RuneCountInString(event.Subject) > longestEventSubject ||
		utf8.RuneCountInString(event.Correlation.String()) > longestCorrelation
}

func (o *EventOutbox) Due(_ context.Context, now time.Time, limit int) ([]core.OutboxEvent, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var due []core.OutboxEvent
	for _, id := range o.order {
		row := o.rows[id]
		if row.sentAt.IsZero() && !row.retryAt.After(now) {
			due = append(due, core.OutboxEvent{PipelineEvent: row.event, Attempts: row.tries})
		}
	}
	slices.SortStableFunc(due, func(a, b core.OutboxEvent) int {
		return o.rows[a.EventID()].retryAt.Compare(o.rows[b.EventID()].retryAt)
	})
	if len(due) > limit {
		due = due[:limit]
	}
	return due, nil
}

func (o *EventOutbox) MarkSent(_ context.Context, eventIDs []core.PipelineEventID, now time.Time) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, id := range eventIDs {
		if row, ok := o.rows[id]; ok && row.sentAt.IsZero() {
			row.sentAt = now
		}
	}
	return nil
}

func (o *EventOutbox) Defer(_ context.Context, eventID core.PipelineEventID, until time.Time) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if row, ok := o.rows[eventID]; ok && row.sentAt.IsZero() {
		row.tries++
		row.retryAt = until
	}
	return nil
}

func (o *EventOutbox) Prune(_ context.Context, now time.Time) (int64, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var pruned int64
	cutoff := now.Add(-core.EventOutboxRetention)
	kept := o.order[:0]
	for _, id := range o.order {
		if row := o.rows[id]; !row.sentAt.IsZero() && row.sentAt.Before(cutoff) {
			delete(o.rows, id)
			pruned++
			continue
		}
		kept = append(kept, id)
	}
	o.order = kept
	return pruned, nil
}
