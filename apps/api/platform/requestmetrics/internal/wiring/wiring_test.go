package wiring_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/background"
	"altune/api/shared/telemetry"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNew_RefusesAModuleWithNoDatabaseToStoreTheOutcomesIn(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	err := background.Try("new module", func() { wiring.New(wiring.Deps{Now: func() time.Time { return at }}) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || panicked.Value != "requestmetrics: New needs a database to store the route outcomes in" {
		t.Errorf("New with no database gave %v, want a panic that names the missing database", err)
	}
}

func TestBuild_RefusesAModuleWithAMissingPartWhenItIsBuilt(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	now := func() time.Time { return at }
	noTokenCarried := func(string) bool { return false }
	cases := map[string]struct {
		parts wiring.Parts
		says  string
	}{
		"a module with no store": {
			parts: wiring.Parts{Now: now, Metrics: telemetry.NewRegistry(), CarriedToken: noTokenCarried},
			says:  "the outcome store is missing",
		},
		"a module with no registry, in the store metrics' words": {
			parts: wiring.Parts{Now: now, Store: memory.NewOutcomeStore(), CarriedToken: noTokenCarried},
			says:  "the store metrics: the metrics registry is missing",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := background.Try("build module", func() { wiring.Build(c.parts) })

			var panicked *background.PanicError
			if !errors.As(err, &panicked) || !strings.Contains(fmt.Sprint(panicked.Value), c.says) {
				t.Errorf("Build of %s gave %v, want a panic at build time that says %q", name, err, c.says)
			}
		})
	}
}
