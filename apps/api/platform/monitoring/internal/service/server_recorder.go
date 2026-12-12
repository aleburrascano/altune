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

func (r *ServerRecorder) Record(ctx context.Context, event domain.ServerEvent) error {
	occurredAt := r.now().UTC()
	if !event.OccurredAt.IsZero() {
		occurredAt = event.OccurredAt.UTC()
	}
	row, err := event.AsClientEvent(occurredAt)
	if err != nil {
		return fmt.Errorf("record server event: %w", err)
	}
	if err := row.Validate(); err != nil {
		return fmt.Errorf("record server event: %w", err)
	}
	if err := r.store.Append(ctx, row); err != nil {
		return fmt.Errorf("record server event: %w", err)
	}
	return nil
}
