package core_test

import (
	"altune/api/search/internal/core"
	"testing"
)

func TestParseResultKind(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    core.ResultKind
		wantErr bool
	}{
		{name: "artist", input: "artist", want: core.ResultKindArtist},
		{name: "album", input: "album", want: core.ResultKindAlbum},
		{name: "track", input: "track", want: core.ResultKindTrack},
		{name: "playlist", input: "playlist", want: core.ResultKindPlaylist},
		{name: "invalid", input: "podcast", wantErr: true},
		{name: "empty", input: "", wantErr: true},
		{name: "uppercase rejected", input: "Artist", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := core.ParseResultKind(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("ParseResultKind(%q) expected error, got %v", tt.input, got)
			}
			if tt.wantErr {
				return
			}
			if err != nil {
				t.Fatalf("ParseResultKind(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseResultKind(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestResultKind_String(t *testing.T) {
	tests := []struct {
		kind core.ResultKind
		want string
	}{
		{core.ResultKindUnknown, "unknown"},
		{core.ResultKindArtist, "artist"},
		{core.ResultKindAlbum, "album"},
		{core.ResultKindTrack, "track"},
		{core.ResultKindPlaylist, "playlist"},
		{core.ResultKind(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.kind.String()
			if got != tt.want {
				t.Errorf("ResultKind(%d).String() = %q, want %q", tt.kind, got, tt.want)
			}
		})
	}
}

func TestConfidence_String(t *testing.T) {
	tests := []struct {
		conf core.Confidence
		want string
	}{
		{core.ConfidenceHigh, "high"},
		{core.ConfidenceMedium, "medium"},
		{core.ConfidenceLow, "low"},
		{core.Confidence(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.conf.String()
			if got != tt.want {
				t.Errorf("Confidence(%d).String() = %q, want %q", tt.conf, got, tt.want)
			}
		})
	}
}

func TestEntityResolutionTier_String(t *testing.T) {
	tests := []struct {
		tier core.EntityResolutionTier
		want string
	}{
		{core.EntityResolutionMBID, "mbid"},
		{core.EntityResolutionISRC, "isrc"},
		{core.EntityResolutionUPC, "upc"},
		{core.EntityResolutionBridge, "bridge"},
		{core.EntityResolutionNone, "none"},
		{core.EntityResolutionTier(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.tier.String()
			if got != tt.want {
				t.Errorf("EntityResolutionTier(%d).String() = %q, want %q", tt.tier, got, tt.want)
			}
		})
	}
}

func TestIsCanonicalContentProvider(t *testing.T) {
	t.Parallel()
	if core.CanonicalContentProvider != core.ProviderDeezer {
		t.Fatalf("CanonicalContentProvider = %v, want %v", core.CanonicalContentProvider, core.ProviderDeezer)
	}
	for _, tt := range persistedProviders {
		p := tt.provider
		want := p == core.ProviderDeezer
		if got := core.IsCanonicalContentProvider(p); got != want {
			t.Errorf("IsCanonicalContentProvider(%v) = %v, want %v", p, got, want)
		}
	}
}

func TestProviderStatus_String(t *testing.T) {
	tests := []struct {
		status core.ProviderStatus
		want   string
	}{
		{core.ProviderStatusOK, "ok"},
		{core.ProviderStatusTimeout, "timeout"},
		{core.ProviderStatusError, "error"},
		{core.ProviderStatusRateLimited, "rate_limited"},
		{core.ProviderStatusCircuitOpen, "circuit_open"},
		{core.ProviderStatus(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.status.String()
			if got != tt.want {
				t.Errorf("ProviderStatus(%d).String() = %q, want %q", tt.status, got, tt.want)
			}
		})
	}
}

func TestParseResultKind_RoundTrip(t *testing.T) {
	kinds := []core.ResultKind{core.ResultKindArtist, core.ResultKindAlbum, core.ResultKindTrack, core.ResultKindPlaylist}
	for _, k := range kinds {
		t.Run(k.String(), func(t *testing.T) {
			parsed, err := core.ParseResultKind(k.String())
			if err != nil {
				t.Fatalf("round-trip failed for %v: %v", k, err)
			}
			if parsed != k {
				t.Errorf("round-trip: got %v, want %v", parsed, k)
			}
		})
	}
}

func TestResolutionTierStamp_ZeroValueIsUnstamped(t *testing.T) {
	var zero core.ResolutionTierStamp
	if zero.Stamped || zero.Tier != core.EntityResolutionNone {
		t.Errorf("zero stamp = %+v, want unstamped at none", zero)
	}
	got := core.StampResolutionTier(core.EntityResolutionNone)
	if !got.Stamped || got.Tier != core.EntityResolutionNone {
		t.Errorf("StampResolutionTier(none) = %+v, want stamped at none", got)
	}
}
