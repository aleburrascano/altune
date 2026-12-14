package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/ports"
	"context"
	"errors"
)

var _ ports.FetchLane = backgroundLane{}

type backgroundLane struct{}

func (backgroundLane) Enter(ctx context.Context) context.Context {
	return outbound.BackgroundLane(ctx)
}

func (backgroundLane) Refused(err error) bool {
	return errors.Is(err, outbound.ErrNoSpareCapacity)
}
