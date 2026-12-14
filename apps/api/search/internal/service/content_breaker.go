package service

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/domain"
	"context"
	"errors"
)

var errCircuitOpen = errors.New("provider circuit open")

type BreakerCall struct {
	cb       *CircuitBreaker
	provider domain.Provider
	adm      Admission
}

func AdmitProviderCall(ctx context.Context, cb *CircuitBreaker, provider domain.Provider) (BreakerCall, bool) {
	adm, ok := cb.AllowRequest(ctx, provider)
	if !ok {
		return BreakerCall{}, false
	}
	return BreakerCall{cb: cb, provider: provider, adm: adm}, true
}

func (c BreakerCall) settle(callerCtx context.Context, err error) {
	switch {
	case err == nil:
		c.cb.RecordSuccess(callerCtx, c.provider, c.adm)
	case callerCtx.Err() != nil, !isProviderHealthFailure(err):
		c.cb.ReleaseProbe(c.provider, c.adm)
	default:
		c.cb.RecordFailure(callerCtx, c.provider, c.adm)
	}
}

func (c BreakerCall) Release() {
	c.cb.ReleaseProbe(c.provider, c.adm)
}

func (c BreakerCall) failPanicked(ctx context.Context, settled *bool) {
	if *settled {
		return
	}
	c.cb.RecordFailure(ctx, c.provider, c.adm)
}

func GuardedFetch[T any](
	callerCtx context.Context,
	cb *CircuitBreaker,
	provider domain.Provider,
	call func() (T, error),
) (T, error) {
	c, ok := AdmitProviderCall(callerCtx, cb, provider)
	if !ok {
		var zero T
		return zero, errCircuitOpen
	}
	return RunAdmitted(callerCtx, c, BreakerOutcome, call)
}

func RunAdmitted[T any](
	callerCtx context.Context,
	c BreakerCall,
	outcome func(error) error,
	call func() (T, error),
) (T, error) {
	settled := false
	defer c.failPanicked(callerCtx, &settled)
	res, err := call()
	settled = true
	c.settle(callerCtx, outcome(err))
	return res, err
}

func BreakerOutcome(err error) error {
	if IsPartialResult(err) {
		return nil
	}
	return err
}

func IsPartialResult(err error) bool {
	var partial *domain.PartialResultError
	return errors.As(err, &partial)
}

type upstreamRefusal interface {
	RateLimited() bool
	ServerFailure() bool
}

type transportError interface {
	error
	Timeout() bool
}

type persistentAuthFailure interface {
	PersistentAuthFailure() bool
}

type badPayload interface {
	BadPayload() bool
}

func isProviderHealthFailure(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, domain.ErrProviderRateLimitQueueTimeout) || errors.Is(err, outbound.ErrNoSpareCapacity) {
		return false
	}
	var auth persistentAuthFailure
	if errors.As(err, &auth) && auth.PersistentAuthFailure() {
		return true
	}
	var payload badPayload
	if errors.As(err, &payload) && payload.BadPayload() {
		return true
	}
	var refusal upstreamRefusal
	if errors.As(err, &refusal) {
		return refusal.ServerFailure() || refusal.RateLimited()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var transport transportError
	return errors.As(err, &transport)
}

func circuitOpenContentResponse(providerName domain.Provider) *ContentFetchResponse {
	return &ContentFetchResponse{
		ProviderName: providerName,
		Status:       domain.ProviderStatusCircuitOpen,
		Items:        []domain.SearchResult{},
	}
}
