package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"time"
)

const artistEmitTimeout = 3 * time.Second

type DiscographyObserver interface {
	emit(ctx context.Context, artistRef string, merged []core.MergedRelease)
}

type NoDiscographyObserver struct{}

func (NoDiscographyObserver) emit(context.Context, string, []core.MergedRelease) {}

type DiscographyTelemetry struct {
	eventStore ports.EventStore
	bg         *background.Tracker
	now        clock.Func
}

func NewDiscographyTelemetry(eventStore ports.EventStore, bg *background.Tracker, now clock.Func) (*DiscographyTelemetry, error) {
	if err := requireCollaborators("the discography telemetry",
		collaborator{"an event store", eventStore == nil},
		collaborator{"a background tracker", bg == nil},
		collaborator{"a clock", now == nil},
	); err != nil {
		return nil, err
	}
	return &DiscographyTelemetry{eventStore: eventStore, bg: bg, now: now}, nil
}

func (t *DiscographyTelemetry) emit(parentCtx context.Context, artistRef string, merged []core.MergedRelease) {
	payload, ok := t.safePayload(parentCtx, artistRef, merged)
	if !ok {
		return
	}
	occurredAt := t.now().UTC()
	t.bg.LaunchWithin(parentCtx, "discography.telemetry.emit", artistEmitTimeout, func(ctx context.Context) {
		t.append(ctx, occurredAt, payload)
	})
}

func (t *DiscographyTelemetry) append(ctx context.Context, occurredAt time.Time, payload core.EventPayload) {
	event := core.InteractionEvent{
		OccurredAt: occurredAt,
		UserId:     ids.SystemUserId(),
		Type:       core.InteractionTypeDiscographyObserved,
		Payload:    payload,
	}
	if err := t.eventStore.Append(ctx, event); err != nil {
		slog.WarnContext(ctx, "discography.telemetry.emit_failed", logging.KeyError, err)
	}
}

func (t *DiscographyTelemetry) safePayload(ctx context.Context, artistRef string, merged []core.MergedRelease) (payload core.EventPayload, ok bool) {
	defer background.RecoverContext(ctx, "discography.telemetry.build_panicked")
	payload, err := buildDiscographyPayload(artistRef, merged)
	if err != nil {
		slog.WarnContext(ctx, "discography.telemetry.payload_failed", logging.KeyError, err)
		return nil, false
	}
	return payload, true
}

func buildDiscographyPayload(artistRef string, merged []core.MergedRelease) (core.EventPayload, error) {
	providerCounts, singleProvider, singleProviderNoID := countProviders(merged)
	return eventPayload(
		core.Field(core.PayloadKeyArtistRef, artistRef),
		core.Field(core.PayloadKeyReleases, len(merged)),
		core.Field(core.PayloadKeySingleProvider, singleProvider),
		core.Field(core.PayloadKeySingleProviderNoId, singleProviderNoID),
		core.Field(core.PayloadKeyProviderCounts, providerCounts),
	)
}

func countProviders(merged []core.MergedRelease) (providerCounts map[string]int, singleProvider, singleProviderNoID int) {
	providerCounts = make(map[string]int)
	for _, m := range merged {
		if len(m.Providers) == 1 {
			singleProvider++
		}
		if len(m.Providers) == 1 && !idBacked(m) {
			singleProviderNoID++
		}
		for p := range m.Providers {
			providerCounts[p.String()]++
		}
	}
	return providerCounts, singleProvider, singleProviderNoID
}

func idBacked(m core.MergedRelease) bool {
	return m.HasStrongID || m.IDVerified
}
