package event

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
)

func Prune(ports.EventRetention, clock.Func) func(context.Context) error {
	return func(context.Context) error { return nil }
}
