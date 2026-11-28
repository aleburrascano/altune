package goapi_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"errors"
	"testing"
	"time"
)

func TestPanelReasonNeverPairsLiveWithAFailure(t *testing.T) {
	cases := []struct {
		status        domain.Status
		failureReason string
		want          string
	}{
		{domain.StatusUp, domain.ReasonDown, ""},
		{domain.StatusConnecting, domain.ReasonDown, "connecting"},
		{domain.StatusConnecting, "", "connecting"},
		{domain.StatusDown, domain.ReasonAuth, domain.ReasonAuth},
		{domain.StatusDown, domain.ReasonDown, domain.ReasonDown},
	}
	for _, tc := range cases {
		if got := tc.status.PanelReason(tc.failureReason); got != tc.want {
			t.Errorf("%v.PanelReason(%q) = %q, want %q", tc.status, tc.failureReason, got, tc.want)
		}
	}
}

func TestStatusNamesItsStateAndPanel(t *testing.T) {
	cases := []struct {
		status domain.Status
		name   string
		panel  string
	}{
		{domain.StatusUp, "up", "live"},
		{domain.StatusDown, "down", "source_down"},
		{domain.StatusConnecting, "connecting", "stale"},
		{domain.Status(99), "unknown", "stale"},
	}
	for _, tc := range cases {
		if got := tc.status.String(); got != tc.name {
			t.Errorf("Status(%d).String() = %q, want %q", int32(tc.status), got, tc.name)
		}
		if got := tc.status.PanelState(); got != tc.panel {
			t.Errorf("Status(%d).PanelState() = %q, want %q", int32(tc.status), got, tc.panel)
		}
	}
}

func TestCredentialHealthIsOKOnlyAfterARefreshWithNoFailureSince(t *testing.T) {
	refreshed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		health domain.CredentialHealth
		want   bool
	}{
		{"never refreshed", domain.CredentialHealth{}, false},
		{"never refreshed, failing", domain.CredentialHealth{ConsecutiveFailures: 1}, false},
		{"refreshed", domain.CredentialHealth{LastRefresh: refreshed}, true},
		{"refreshed, failing since", domain.CredentialHealth{LastRefresh: refreshed, ConsecutiveFailures: 1}, false},
	}
	for _, tc := range cases {
		if got := tc.health.OK(); got != tc.want {
			t.Errorf("%s: OK() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestStaticTokenSourceReturnsToken(t *testing.T) {
	got, err := domain.StaticTokenSource("op-token").Token(context.Background())
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	if got != "op-token" {
		t.Fatalf("Token = %q, want op-token", got)
	}
}

func TestStaticTokenSourceEmptyFailsClosed(t *testing.T) {
	_, err := domain.StaticTokenSource("").Token(context.Background())
	if !errors.Is(err, domain.ErrNoToken) {
		t.Fatalf("empty token error = %v, want ErrNoToken", err)
	}
}
