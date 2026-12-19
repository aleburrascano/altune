package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
	"errors"
	"strings"
	"testing"
)

func TestNewGetRelatedTracksService_RefusesAMissingCollaborator(t *testing.T) {
	cases := []struct {
		name      string
		providers map[string]ports.RelatedTracksProvider
		breaker   *shell.CircuitBreaker
		missing   string
	}{
		{"no providers", nil, shell.NewCircuitBreaker(clock.Now), "providers"},
		{"no breaker", map[string]ports.RelatedTracksProvider{}, nil, "breaker"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, err := shell.NewGetRelatedTracksService(tc.providers, tc.breaker)
			if !errors.Is(err, core.ErrRelatedCollaboratorRequired) || svc != nil || !strings.Contains(err.Error(), tc.missing) {
				t.Errorf("svc = %v, err = %v; want nil and related.ErrCollaboratorRequired naming %q", svc, err, tc.missing)
			}
		})
	}
}

func TestGetRelatedTracksService_Execute(t *testing.T) {
	tests := []struct {
		name       string
		provider   core.Provider
		fake       *memory.FakeRelatedProvider
		limit      int
		wantStatus core.ProviderStatus
		wantCount  int
	}{
		{
			name:       "unknown provider",
			provider:   core.ProviderDeezer,
			fake:       &memory.FakeRelatedProvider{Results: []core.SearchResult{memory.NewResult(core.ResultKindTrack, "a")}},
			limit:      20,
			wantStatus: core.ProviderStatusError,
			wantCount:  0,
		},
		{
			name:       "provider returns error",
			provider:   core.ProviderSoundCloud,
			fake:       &memory.FakeRelatedProvider{Err: errors.New("boom")},
			limit:      20,
			wantStatus: core.ProviderStatusError,
			wantCount:  0,
		},
		{
			name:     "ok slices to limit",
			provider: core.ProviderSoundCloud,
			fake: &memory.FakeRelatedProvider{Results: []core.SearchResult{
				memory.NewResult(core.ResultKindTrack, "a"), memory.NewResult(core.ResultKindTrack, "b"), memory.NewResult(core.ResultKindTrack, "c"),
			}},
			limit:      2,
			wantStatus: core.ProviderStatusOK,
			wantCount:  2,
		},
		{
			name:     "ok no truncation when under limit",
			provider: core.ProviderSoundCloud,
			fake: &memory.FakeRelatedProvider{Results: []core.SearchResult{
				memory.NewResult(core.ResultKindTrack, "a"),
			}},
			limit:      20,
			wantStatus: core.ProviderStatusOK,
			wantCount:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := memory.NewRelatedTracks(t, map[string]ports.RelatedTracksProvider{
				"soundcloud": tt.fake,
			})

			resp, err := svc.Execute(t.Context(), tt.provider, "123", tt.limit)
			if err != nil {
				t.Fatalf("Execute error: %v", err)
			}
			if resp.Status != tt.wantStatus {
				t.Errorf("status = %v, want %v", resp.Status, tt.wantStatus)
			}
			if len(resp.Items) != tt.wantCount {
				t.Errorf("item count = %d, want %d", len(resp.Items), tt.wantCount)
			}
			if resp.Items == nil {
				t.Error("Items must never be nil (JSON null vs [])")
			}
		})
	}
}
