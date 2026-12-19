package shell

import (
	"altune/api/overseer/internal/core"
	"context"
)

type NullEventSource struct {
	events chan core.Event
	down   error
}

func NewNullEventSource(down error) *NullEventSource {
	return &NullEventSource{events: make(chan core.Event), down: down}
}

func (n *NullEventSource) Run(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
func (n *NullEventSource) Events() <-chan core.Event     { return n.events }
func (n *NullEventSource) Status() core.Status           { return core.StatusDown }

func (n *NullEventSource) LastError() error {
	return &core.SourceDownError{Op: "stream", Err: n.down}
}

func (n *NullEventSource) Health() (core.Status, error) { return core.StatusDown, n.LastError() }

func (n *NullEventSource) Drain() []core.Event { return nil }

func (n *NullEventSource) Dropped() int { return 0 }
