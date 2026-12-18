package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"context"
	"fmt"
)

type ServerRecorder struct {
	store ports.ClientEventStore
	now   clock.Func
}

func NewServerRecorder(store ports.ClientEventStore, now clock.Func) (*ServerRecorder, error) {
	if store == nil || now == nil {
		return nil, ErrCollaboratorRequired
	}
	return &ServerRecorder{store: store, now: now}, nil
}

func (r *ServerRecorder) Record(ctx context.Context, events ...domain.ServerEvent) error {
	rows := make([]domain.ClientEvent, len(events))
	for i, event := range events {
		row, err := r.rowOf(event)
		if err != nil {
			return fmt.Errorf("record server event %s: %w", event.EventId, err)
		}
		rows[i] = row
	}
	if err := r.store.Append(ctx, rows...); err != nil {
		return fmt.Errorf("record %d server events: %w", len(events), err)
	}
	return nil
}

func (r *ServerRecorder) rowOf(event domain.ServerEvent) (domain.ClientEvent, error) {
	occurredAt := r.now().UTC()
	if !event.OccurredAt.IsZero() {
		occurredAt = event.OccurredAt.UTC()
	}
	row, err := event.AsClientEvent(occurredAt)
	if err != nil {
		return domain.ClientEvent{}, fmt.Errorf("name the event: %w", err)
	}
	if err := row.Validate(); err != nil {
		return domain.ClientEvent{}, fmt.Errorf("validate the event: %w", err)
	}
	return row, nil
}
