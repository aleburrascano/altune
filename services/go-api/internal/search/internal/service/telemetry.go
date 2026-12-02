package service

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	telemetryTopN     = 10
	pipelineVersionV2 = "v2"
	emitTimeout       = 3 * time.Second
)

const shownSignaturesCap = 200

type SearchTelemetry struct {
	eventStore ports.EventStore
	activity   ports.ActivityFeed
	bg         *background.Tracker
}

func newSearchTelemetry(eventStore ports.EventStore, activity ports.ActivityFeed, bg *background.Tracker) *SearchTelemetry {
	return &SearchTelemetry{eventStore: eventStore, activity: activity, bg: bg}
}

func (t *SearchTelemetry) emit(parentCtx context.Context, run searchRun, page firstPage, explorationRate float64) {
	if err := ids.GuardNotSystem(run.userId); err != nil {
		return
	}
	fields := searchPerformedPayload(page.shown, shownSignatures(page.fullSlate, page.related))
	if page.explored {
		fields.Exploration = true
		fields.ExplorationRate = &explorationRate
	}
	page.timing.addTo(&fields)
	payload, err := fields.payload()
	if err != nil {
		slog.WarnContext(parentCtx, "search.v2.telemetry_payload_failed", logging.KeyError, err)
		return
	}
	event := domain.InteractionEvent{
		OccurredAt: run.startedAt,
		UserId:     run.userId,
		Type:       domain.InteractionTypeSearchPerformed,
		QueryNorm:  run.queryNorm,
		SearchId:   domain.SearchID(run.searchId),
		Payload:    payload,
	}
	t.bg.LaunchWithin(parentCtx, "telemetry.emit", emitTimeout, func(ctx context.Context) { t.append(ctx, event) })
}

const tailNoiseTopK = 5

type searchPerformedFields struct {
	ResultCount     int
	ZeroResult      bool
	TailNoiseTop5   int
	PipelineVersion string
	ShownSignatures []string
	Top             []shownTop
	Exploration     bool
	ExplorationRate *float64
	FanoutMs        int64
	RankMs          int64
	ArtworkMs       int64
	FavoritesMs     int64
	RelatedMs       int64
	TotalMs         int64
	Cached          bool
	Partial         bool
}

func (f searchPerformedFields) payload() (domain.EventPayload, error) {
	top := make([]domain.EventPayload, len(f.Top))
	for i, t := range f.Top {
		entry, err := t.payload()
		if err != nil {
			return nil, err
		}
		top[i] = entry
	}
	fields := []domain.PayloadField{
		domain.Field("result_count", f.ResultCount),
		domain.Field(domain.PayloadKeyZeroResult, f.ZeroResult),
		domain.Field(domain.PayloadKeyTailNoiseTop5, f.TailNoiseTop5),
		domain.Field("pipeline_version", f.PipelineVersion),
		domain.Field(domain.PayloadKeyShownSignatures, f.ShownSignatures),
		domain.Field("fanout_ms", f.FanoutMs),
		domain.Field("rank_ms", f.RankMs),
		domain.Field("artwork_ms", f.ArtworkMs),
		domain.Field("favorites_ms", f.FavoritesMs),
		domain.Field("related_ms", f.RelatedMs),
		domain.Field("total_ms", f.TotalMs),
		domain.Field("cached", f.Cached),
		domain.Field("partial", f.Partial),
	}
	if len(top) > 0 {
		fields = append(fields, domain.Field("top", top))
	}
	if f.Exploration {
		fields = append(fields, domain.Field("exploration", f.Exploration))
	}
	if f.ExplorationRate != nil {
		fields = append(fields, domain.Field("exploration_rate", *f.ExplorationRate))
	}
	return eventPayload(fields...)
}

type shownTop struct {
	Position int
	Kind     string
	Title    string
	Subtitle string
	Sources  []string
}

func eventPayload(fields ...domain.PayloadField) (domain.EventPayload, error) {
	payload, err := domain.NewEventPayload(fields...)
	if err != nil {
		return nil, fmt.Errorf("build event payload: %w", err)
	}
	return payload, nil
}

func (t shownTop) payload() (domain.EventPayload, error) {
	return eventPayload(
		domain.Field("position", t.Position),
		domain.Field("kind", t.Kind),
		domain.Field("title", t.Title),
		domain.Field("subtitle", t.Subtitle),
		domain.Field("sources", t.Sources),
	)
}

func searchPerformedPayload(shown []domain.SearchResult, shownSigs []string) searchPerformedFields {
	return searchPerformedFields{
		ResultCount:     len(shown),
		ZeroResult:      len(shown) == 0,
		TailNoiseTop5:   TailNoiseInTopK(shown, tailNoiseTopK),
		PipelineVersion: pipelineVersionV2,
		ShownSignatures: shownSigs,
		Top:             buildShownTop(shown),
	}
}

func (t *SearchTelemetry) append(ctx context.Context, event domain.InteractionEvent) {
	ctx = logging.ContextWithSubjectUser(ctx, event.UserId.String())
	if err := t.eventStore.Append(ctx, event); err != nil {
		slog.WarnContext(ctx, "search.v2.telemetry_emit_failed",
			"search_id", event.SearchId,
			logging.KeyError, err)
		return
	}
	t.activity.EmitActivity(domain.InteractionTypeSearchPerformed.String())
}

func shownSignatures(slate []domain.SearchResult, related []domain.RelatedGroup) []string {
	sigs := make([]string, 0, len(slate))
	seen := make(map[string]bool, len(slate))
	add := func(r domain.SearchResult) {
		sig := domain.SignatureOf(r)
		if seen[sig] || len(sigs) >= shownSignaturesCap {
			return
		}
		seen[sig] = true
		sigs = append(sigs, sig)
	}
	for _, r := range slate {
		add(r)
	}
	for _, g := range related {
		for _, r := range g.Items {
			add(r)
		}
	}
	return sigs
}

func buildShownTop(results []domain.SearchResult) []shownTop {
	n := len(results)
	if n > telemetryTopN {
		n = telemetryTopN
	}
	top := make([]shownTop, 0, n)
	for i := 0; i < n; i++ {
		r := results[i]
		providers := make([]string, 0, len(r.Sources))
		for _, src := range r.Sources {
			providers = append(providers, src.Provider.String())
		}
		top = append(top, shownTop{
			Position: i,
			Kind:     r.Kind.String(),
			Title:    r.Title,
			Subtitle: r.Subtitle,
			Sources:  providers,
		})
	}
	return top
}
