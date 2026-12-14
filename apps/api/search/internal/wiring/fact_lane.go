package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"net/http"
)

var _ ports.RefitLane = BackgroundLane{}

type BackgroundLane struct{}

func (BackgroundLane) Enter(ctx context.Context) context.Context {
	return outbound.BackgroundLane(ctx)
}

var _ ports.RefitLane = PatientLane{}

type PatientLane struct{ BackgroundLane }

func (PatientLane) Enter(ctx context.Context) context.Context {
	return outbound.PatientLane(ctx)
}

func (BackgroundLane) Refused(err error) bool {
	return errors.Is(err, outbound.ErrNoSpareCapacity) || hostRefused(err)
}

func (BackgroundLane) Closed(err error) bool {
	return errors.Is(err, outbound.ErrBackgroundHalted) || hostRefused(err)
}

func hostRefused(err error) bool {
	var host interface{ Refused() bool }
	if errors.As(err, &host) && host.Refused() {
		return true
	}
	var upstream interface{ UpstreamStatus() int }
	return errors.As(err, &upstream) && (upstream.UpstreamStatus() == http.StatusForbidden || upstream.UpstreamStatus() == http.StatusTooManyRequests)
}
