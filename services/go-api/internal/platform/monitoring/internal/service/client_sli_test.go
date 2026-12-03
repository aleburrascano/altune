package service_test

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/platform/monitoring/internal/service"
	"context"
	"errors"
	"testing"
	"time"
)

type fakeHealth struct {
	totals map[string]uint64
	err    error
}

func (f fakeHealth) HealthTotals(context.Context, domain.ClientEventType, []string, time.Time, time.Time) (map[string]uint64, error) {
	return f.totals, f.err
}

type fakeAuthFailures struct {
	total uint64
	err   error
}

func (f fakeAuthFailures) AuthFailureTotal(context.Context, time.Time, time.Time) (uint64, error) {
	return f.total, f.err
}

func TestClientSLI_ComputesPlayAndSignInFromTheFixtureEvents(t *testing.T) {
	cases := []struct {
		name        string
		health      fakeHealth
		failures    uint64
		playGood    uint64
		playTotal   uint64
		signInGood  uint64
		signInTotal uint64
	}{
		{"good window", fakeHealth{totals: map[string]uint64{"play_attempt": 100, "play_ok": 98, "signin_ok": 40}}, 2, 98, 100, 40, 42},
		{"bad window", fakeHealth{totals: map[string]uint64{"play_attempt": 100, "play_ok": 10, "signin_ok": 1}}, 30, 10, 100, 1, 31},
		{"empty window", fakeHealth{}, 0, 0, 0, 0, 0},
		{"more plays than attempts is capped at the attempts", fakeHealth{totals: map[string]uint64{"play_attempt": 5, "play_ok": 9}}, 0, 5, 5, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sli, err := service.NewClientSLI(tc.health, fakeAuthFailures{total: tc.failures})
			if err != nil {
				t.Fatal(err)
			}

			counts, err := sli.ClientSLI(context.Background(), testNow.Add(-time.Hour), testNow)
			if err != nil {
				t.Fatalf("ClientSLI: %v", err)
			}
			if good, total := counts.Play(); good != tc.playGood || total != tc.playTotal {
				t.Errorf("play = %d of %d, want %d of %d", good, total, tc.playGood, tc.playTotal)
			}
			if good, total := counts.SignIn(); good != tc.signInGood || total != tc.signInTotal {
				t.Errorf("sign-in = %d of %d, want %d of %d", good, total, tc.signInGood, tc.signInTotal)
			}
		})
	}
}

func TestClientSLI_FailsWhenEitherSourceFailsAndRefusesMissingSources(t *testing.T) {
	boom := errors.New("down")
	for name, sli := range map[string]struct {
		health fakeHealth
		auth   fakeAuthFailures
	}{
		"health": {fakeHealth{err: boom}, fakeAuthFailures{}},
		"auth":   {fakeHealth{}, fakeAuthFailures{err: boom}},
	} {
		reader, err := service.NewClientSLI(sli.health, sli.auth)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := reader.ClientSLI(context.Background(), testNow, testNow); !errors.Is(err, boom) {
			t.Errorf("%s failure: error = %v, want the source's failure", name, err)
		}
	}
	if _, err := service.NewClientSLI(nil, fakeAuthFailures{}); !errors.Is(err, service.ErrClientSLISourcesRequired) {
		t.Errorf("nil health reader: error = %v, want ErrClientSLISourcesRequired", err)
	}
}
