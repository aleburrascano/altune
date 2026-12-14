package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"net/http"
)

var _ ports.FetchLane = BackgroundLane{}

type BackgroundLane struct{}

func (BackgroundLane) Enter(ctx context.Context) context.Context {
	return outbound.BackgroundLane(ctx)
}

func (BackgroundLane) Refused(err error) bool {
	if errors.Is(err, outbound.ErrNoSpareCapacity) {
		return true
	}
	var status outbound.StatusError
	return errors.As(err, &status) && (status.Status == http.StatusForbidden || status.Status == http.StatusTooManyRequests)
}
