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

func TestBuild_RefusesAModuleWithNoStoreWhenItIsBuilt(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	err := background.Try("build module", func() {
		wiring.Build(wiring.Parts{Now: func() time.Time { return at }, Metrics: telemetry.NewRegistry(), CarriedToken: func(string) bool { return false }})
	})

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || !strings.Contains(fmt.Sprint(panicked.Value), "the outcome store is missing") {
		t.Errorf("Build with no store gave %v, want a panic at build time that says %q", err, "the outcome store is missing")
	}
}

func TestBuild_RefusesAModuleWithNoRegistryInTheStoreMetricsWords(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	err := background.Try("build module", func() {
		wiring.Build(wiring.Parts{Now: func() time.Time { return at }, Store: memory.NewOutcomeStore(), CarriedToken: func(string) bool { return false }})
	})

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || !strings.Contains(fmt.Sprint(panicked.Value), "the store metrics: the metrics registry is missing") {
		t.Errorf("Build with no registry gave %v, want a panic at build time that says %q", err, "the store metrics: the metrics registry is missing")
	}
}
