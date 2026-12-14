package pacing

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
)

var (
	ErrNoSpareCapacity  = errors.New("no spare pacing capacity for a background request")
	ErrBackgroundHalted = fmt.Errorf("%w: the host refused the address and no live request has succeeded since", ErrNoSpareCapacity)
)

type laneKey struct{}

type strictKey struct{}

type refusalsKey struct{}

type lane struct{ patient bool }

func Background(ctx context.Context) context.Context {
	return context.WithValue(ctx, laneKey{}, lane{})
}

func PatientBackground(ctx context.Context) context.Context {
	return context.WithValue(ctx, laneKey{}, lane{patient: true})
}

func Strict(ctx context.Context) context.Context {
	return context.WithValue(ctx, strictKey{}, struct{}{})
}

func isBackground(ctx context.Context) bool {
	_, ok := ctx.Value(laneKey{}).(lane)
	return ok
}

func isPatient(ctx context.Context) bool {
	l, ok := ctx.Value(laneKey{}).(lane)
	return ok && l.patient
}

func NeverRetried(ctx context.Context) bool {
	_, strict := ctx.Value(strictKey{}).(struct{})
	return strict || isBackground(ctx)
}

var hostRefusalStatuses = map[string][]int{
	"musicbrainz.org": {http.StatusServiceUnavailable},
}

func Refused(host string, status int) bool {
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return true
	}
	for _, s := range hostRefusalStatuses[host] {
		if s == status {
			return true
		}
	}
	return false
}

type Refusals struct {
	mu    sync.Mutex
	hooks []func()
}

func TrackRefusals(ctx context.Context) (context.Context, *Refusals) {
	r := &Refusals{}
	return context.WithValue(ctx, refusalsKey{}, r), r
}

func OnRefusal(ctx context.Context, hook func()) {
	if r, ok := ctx.Value(refusalsKey{}).(*Refusals); ok {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.hooks = append(r.hooks, hook)
	}
}

func (r *Refusals) Report() {
	r.mu.Lock()
	hooks := append([]func(){}, r.hooks...)
	r.mu.Unlock()
	for _, hook := range hooks {
		hook()
	}
}
