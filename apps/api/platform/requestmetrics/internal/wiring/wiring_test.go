package wiring_test

import (
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/background"
	"errors"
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
