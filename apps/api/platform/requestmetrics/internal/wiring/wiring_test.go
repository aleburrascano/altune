package wiring_test

import (
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"errors"
	"testing"
)

func TestNew_RefusesAModuleWithNoDatabaseToStoreTheOutcomesIn(t *testing.T) {
	err := background.Try("new module", func() { wiring.New(wiring.Deps{Now: clock.Now}) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || panicked.Value != "requestmetrics: New needs a database to store the route outcomes in" {
		t.Errorf("New with no database gave %v, want a panic that names the missing database", err)
	}
}
