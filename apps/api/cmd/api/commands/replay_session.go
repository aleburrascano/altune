package commands

import (
	"altune/api/cmd/api/commands/journey"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/cmd/api/commands/throttle"
	"altune/api/platform/outbound"
	"altune/api/search"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type replaySession struct {
	module    *search.Module
	transport http.RoundTripper
	pacing    searchreplay.Pacing
}

func replayContext() context.Context {
	return outbound.StrictLane(context.Background())
}

func openReplaySession(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) (*replaySession, error) {
	var watch throttle.Watch
	module, transport, err := journey.EvalModuleWrapped(ctx, cfg, pool, watch.Wrap)
	if err != nil {
		return nil, fmt.Errorf("open the replay session: %w", err)
	}
	return &replaySession{
		module:    module,
		transport: transport,
		pacing:    searchreplay.Pacing{Gap: captureGap, Sleep: clock.Sleep, Stop: watch.Err},
	}, nil
}
