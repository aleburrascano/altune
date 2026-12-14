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
	var host interface{ Refused() bool }
	if errors.As(err, &host) && host.Refused() {
		return true
	}
	var upstream interface{ UpstreamStatus() int }
	return errors.As(err, &upstream) && (upstream.UpstreamStatus() == http.StatusForbidden || upstream.UpstreamStatus() == http.StatusTooManyRequests)
}
