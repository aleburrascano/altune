package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
)

func TestFetchProviderResults_ClassifiesFailureStatus(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want core.ProviderStatus
	}{
		{name: "client deadline", err: &url.Error{Op: "Get", URL: "https://p.test", Err: context.DeadlineExceeded}, want: core.ProviderStatusTimeout},
		{name: "bare deadline", err: fmt.Errorf("fetch: %w", context.DeadlineExceeded), want: core.ProviderStatusTimeout},
		{name: "upstream 429", err: fmt.Errorf("fetch: %w", memory.UpstreamStatusError(429)), want: core.ProviderStatusRateLimited},
		{name: "upstream 503", err: memory.UpstreamStatusError(503), want: core.ProviderStatusError},
		{name: "connection refused", err: memory.ErrUpstreamDown, want: core.ProviderStatusError},
		{name: "plain error", err: errors.New("bad payload"), want: core.ProviderStatusError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			results, degraded := shell.FetchProviderResults(t.Context(), shell.NewCircuitBreaker(clock.Now), core.ProviderITunes, "id-1", "test.provider_failed",
				func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
					return nil, tc.err
				})
			if results != nil || degraded == nil {
				t.Fatalf("results = %v, degraded = %v, want a degraded response", results, degraded)
			}
			if degraded.Status != tc.want || degraded.Unserved {
				t.Errorf("status = %v (unserved %v), want %v served", degraded.Status, degraded.Unserved, tc.want)
			}
			if degraded.Items == nil || len(degraded.Items) != 0 {
				t.Errorf("items = %v, want an empty slice", degraded.Items)
			}
		})
	}
}

func TestOkContentResponse_nilResultsCoercedToEmptySlice(t *testing.T) {
	resp := shell.OkContentResponse(core.ProviderDeezer, nil, 10)
	if resp.Items == nil {
		t.Fatal("Items = nil, want a non-nil empty slice")
	}
	if len(resp.Items) != 0 {
		t.Fatalf("Items = %d, want 0", len(resp.Items))
	}
	if resp.Status != core.ProviderStatusOK {
		t.Errorf("Status = %v, want OK", resp.Status)
	}
}
