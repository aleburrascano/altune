package shell

import (
	"altune/api/search/internal/core"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"errors"
	"log/slog"
)

type ContentFetchResponse struct {
	ProviderName core.Provider
	Status       core.ProviderStatus
	Items        []core.SearchResult
	Partial      bool
	Unserved     bool
	FallbackFrom core.Provider
}

func failedContentResponse(providerName core.Provider, status core.ProviderStatus) *ContentFetchResponse {
	return &ContentFetchResponse{
		ProviderName: providerName,
		Status:       status,
		Items:        []core.SearchResult{},
	}
}

func UnservedContentResponse(providerName core.Provider) *ContentFetchResponse {
	resp := failedContentResponse(providerName, core.ProviderStatusError)
	resp.Unserved = true
	return resp
}

func contentFailureStatus(err error) core.ProviderStatus {
	var refusal upstreamRefusal
	if errors.As(err, &refusal) && refusal.RateLimited() {
		return core.ProviderStatusRateLimited
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return core.ProviderStatusTimeout
	}
	var transport transportError
	if errors.As(err, &transport) && transport.Timeout() {
		return core.ProviderStatusTimeout
	}
	return core.ProviderStatusError
}

func FetchProviderResults(
	ctx context.Context,
	cb *CircuitBreaker,
	providerName core.Provider,
	externalID, logKey string,
	fetch func(context.Context, core.Provider, string) ([]core.SearchResult, error),
) ([]core.SearchResult, *ContentFetchResponse) {
	results, _, degraded := FetchProviderContent(ctx, cb, providerName, externalID, logKey, fetch)
	return results, degraded
}

func FetchProviderContent(
	ctx context.Context,
	cb *CircuitBreaker,
	providerName core.Provider,
	externalID, logKey string,
	fetch func(context.Context, core.Provider, string) ([]core.SearchResult, error),
) (results []core.SearchResult, partial bool, degraded *ContentFetchResponse) {
	results, err := GuardedFetch(ctx, cb, providerName, func() ([]core.SearchResult, error) {
		return fetch(ctx, providerName, externalID)
	})
	if errors.Is(err, errCircuitOpen) {
		return nil, false, circuitOpenContentResponse(providerName)
	}
	if IsPartialResult(err) {
		return results, true, nil
	}
	if err != nil {
		return nil, false, failedFetchResponse(ctx, logKey, providerName, externalID, err)
	}
	return results, false, nil
}

func failedFetchResponse(ctx context.Context, logKey string, providerName core.Provider, externalID string, err error) *ContentFetchResponse {
	status := contentFailureStatus(err)
	slog.WarnContext(ctx, logKey,
		"provider", providerName.String(), "external_id", externalID,
		logging.KeyStatus, status.String(), logging.KeyError, redact.Secrets(err.Error()))
	return failedContentResponse(providerName, status)
}

func OkContentResponse(providerName core.Provider, results []core.SearchResult, limit int) *ContentFetchResponse {
	if results == nil {
		results = []core.SearchResult{}
	}
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return &ContentFetchResponse{
		ProviderName: providerName,
		Status:       core.ProviderStatusOK,
		Items:        results,
	}
}

func FallbackContentResponse(substitute, requested core.Provider, results []core.SearchResult, limit int) *ContentFetchResponse {
	resp := OkContentResponse(substitute, results, limit)
	resp.FallbackFrom = requested
	return resp
}
