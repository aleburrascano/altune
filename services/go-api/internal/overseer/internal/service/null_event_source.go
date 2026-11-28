package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"context"
)

type NullEventSource struct {
	events chan domain.Event
	down   error
}

func NewNullEventSource(down error) *NullEventSource {
	return &NullEventSource{events: make(chan domain.Event), down: down}
}

func (n *NullEventSource) Run(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
func (n *NullEventSource) Events() <-chan domain.Event   { return n.events }
func (n *NullEventSource) Status() domain.Status         { return domain.StatusDown }

func (n *NullEventSource) LastError() error {
	return &domain.SourceDownError{Op: "stream", Err: n.down}
}

func (n *NullEventSource) Health() (domain.Status, error) { return domain.StatusDown, n.LastError() }

func (n *NullEventSource) Drain() []domain.Event { return nil }

func (n *NullEventSource) Dropped() int { return 0 }
