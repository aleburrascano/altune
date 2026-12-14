package service

import (
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"time"
)

type stageTimings struct {
	fanOut    time.Duration
	facts     time.Duration
	rank      time.Duration
	artwork   time.Duration
	favorites time.Duration
	related   time.Duration
}

func timeStage(ctx context.Context, now clock.Func, name string, into *time.Duration) (context.Context, func()) {
	stageCtx, stage := telemetry.StartStage(ctx, now, "search."+name)
	return stageCtx, func() { *into = stage.End(nil) }
}

func (t stageTimings) logAttrs(total time.Duration) []any {
	return []any{
		"fanout_ms", t.fanOut.Milliseconds(),
		"facts_ms", t.facts.Milliseconds(),
		"rank_ms", t.rank.Milliseconds(),
		"artwork_ms", t.artwork.Milliseconds(),
		"favorites_ms", t.favorites.Milliseconds(),
		"related_ms", t.related.Milliseconds(),
		"total_ms", total.Milliseconds(),
	}
}

type searchTiming struct {
	stages  stageTimings
	total   time.Duration
	cached  bool
	partial bool
}

func (t searchTiming) addTo(payload *searchPerformedFields) {
	payload.FanoutMs = t.stages.fanOut.Milliseconds()
	payload.RankMs = t.stages.rank.Milliseconds()
	payload.ArtworkMs = t.stages.artwork.Milliseconds()
	payload.FavoritesMs = t.stages.favorites.Milliseconds()
	payload.RelatedMs = t.stages.related.Milliseconds()
	payload.TotalMs = t.total.Milliseconds()
	payload.Cached = t.cached
	payload.Partial = t.partial
}
