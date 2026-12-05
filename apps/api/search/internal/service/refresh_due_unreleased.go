package service

import (
	"altune/api/shared/clock"
	"context"
)

const unreleasedArtistsPerRun = 2

func RefreshDueUnreleased(svc *UnreleasedService, clk clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		return svc.RefreshDue(ctx, clk.UTC(), unreleasedArtistsPerRun)
	}
}
