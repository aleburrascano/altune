package goapi_test

import (
	"altune/api/overseer/internal/core"
	"errors"
	"testing"
	"time"
)

func TestPanelReasonNeverPairsLiveWithAFailure(t *testing.T) {
	cases := []struct {
		status        core.Status
		failureReason string
		want          string
	}{
		{core.StatusUp, core.ReasonDown, ""},
		{core.StatusConnecting, core.ReasonDown, "connecting"},
		{core.StatusConnecting, "", "connecting"},
		{core.StatusDown, core.ReasonAuth, core.ReasonAuth},
		{core.StatusDown, core.ReasonDown, core.ReasonDown},
	}
	for _, tc := range cases {
		if got := tc.status.PanelReason(tc.failureReason); got != tc.want {
			t.Errorf("%v.PanelReason(%q) = %q, want %q", tc.status, tc.failureReason, got, tc.want)
		}
	}
}

func TestStatusNamesItsStateAndPanel(t *testing.T) {
	cases := []struct {
		status core.Status
		name   string
		panel  string
	}{
		{core.StatusUp, "up", "live"},
		{core.StatusDown, "down", "source_down"},
		{core.StatusConnecting, "connecting", "stale"},
		{core.Status(99), "unknown", "stale"},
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
		health core.CredentialHealth
		want   bool
	}{
		{"never refreshed", core.CredentialHealth{}, false},
		{"never refreshed, failing", core.CredentialHealth{ConsecutiveFailures: 1}, false},
		{"refreshed", core.CredentialHealth{LastRefresh: refreshed}, true},
		{"refreshed, failing since", core.CredentialHealth{LastRefresh: refreshed, ConsecutiveFailures: 1}, false},
	}
	for _, tc := range cases {
		if got := tc.health.OK(); got != tc.want {
			t.Errorf("%s: OK() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestStaticTokenSourceReturnsToken(t *testing.T) {
	got, err := core.StaticTokenSource("op-token").Token(t.Context())
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	if got != "op-token" {
		t.Fatalf("Token = %q, want op-token", got)
	}
}

func TestStaticTokenSourceEmptyFailsClosed(t *testing.T) {
	_, err := core.StaticTokenSource("").Token(t.Context())
	if !errors.Is(err, core.ErrNoToken) {
		t.Fatalf("empty token error = %v, want ErrNoToken", err)
	}
}
