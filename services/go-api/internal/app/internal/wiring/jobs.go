package wiring

import (
	"altune/go-api/internal/app/internal/jobs"
	"altune/go-api/internal/download"
	"altune/go-api/internal/library"
	"altune/go-api/internal/platform/monitoring"
	"altune/go-api/internal/playback"
	"altune/go-api/internal/search"
	"altune/go-api/internal/shared/clock"
	"context"
	"errors"
	"fmt"
	"time"
)

func (a *Module) startSimpleJob(ctx context.Context, name jobs.Name, interval time.Duration, run func(context.Context) error, startedAttrs ...any) {
	a.jobs.StartTicker(ctx, name, interval, jobs.WarnOnFailure(name, run), startedAttrs...)
}

func (a *Module) startCatalogJobs(ctx context.Context, cat catalogWiring, playbackModule *playback.Module, disc *search.Module) {
	a.startOrphanedAudioReconcile(ctx, cat.orphanedAudio, cat.audioStore)
	a.startDeletedIdentityErasure(ctx, playbackModule, disc)
	a.startSourceCanary(ctx, cat.download)
	a.startAcquisitionPrune(ctx, cat.download)
	a.startAcquisitionUpgrade(ctx, cat.download)
	a.startAcquisitionRequeue(ctx, cat.download)
}

const orphanedAudioReconcileInterval = 10 * time.Minute

func (a *Module) startOrphanedAudioReconcile(ctx context.Context, queue library.OrphanedAudioQueue, audioStore library.AudioStore) {
	if audioStore == nil {
		return
	}
	svc := library.NewReconcileOrphanedAudioService(queue, audioStore,
		library.NewAudioStoreMetrics(a.metrics), a.jobs.Switch(jobs.OrphanedAudioReconcile))
	a.startSimpleJob(ctx, jobs.OrphanedAudioReconcile, orphanedAudioReconcileInterval, func(ctx context.Context) error {
		if _, err := svc.Execute(ctx); err != nil {
			return fmt.Errorf("reconcile orphaned audio: %w", err)
		}
		return nil
	}, "interval", orphanedAudioReconcileInterval.String())
}

const deletedIdentityErasureInterval = time.Hour

func (a *Module) startDeletedIdentityErasure(ctx context.Context, module *playback.Module, disc *search.Module) {
	a.startSimpleJob(ctx, jobs.DeletedUserDataErasure, deletedIdentityErasureInterval, func(ctx context.Context) error {
		_, queueErr := module.EraseDeletedUserData(ctx)
		return errors.Join(queueErr, disc.EraseDeletedUserData(ctx), monitoring.EraseClientEventsOfDeletedIdentities(ctx, a.clientEvents))
	}, "interval", deletedIdentityErasureInterval.String())
}

const discographyPruneInterval = 24 * time.Hour

func (a *Module) startDiscographyPrune(ctx context.Context, disc *search.Module) {
	clientPrune := monitoring.PruneClientEvents(a.clientEvents, clock.Now)
	a.jobs.StartTicker(ctx, jobs.DiscographyEventPrune, discographyPruneInterval,
		func(ctx context.Context) error { return errors.Join(disc.PruneEvents(ctx), clientPrune(ctx)) },
		"interval", discographyPruneInterval.String())
}

const acquisitionPruneInterval = 24 * time.Hour

func (a *Module) startAcquisitionPrune(ctx context.Context, module *download.Module) {
	a.jobs.StartTicker(ctx, jobs.AcquisitionPrune, acquisitionPruneInterval,
		module.PruneAcquisitionRows, "interval", acquisitionPruneInterval.String())
}

func (a *Module) startVocabularyRefresh(ctx context.Context, vocabStore search.SpellingHintsStore, charts []search.ChartProvider) {
	if vocabStore == nil || len(charts) == 0 {
		return
	}
	const (
		vocabRefreshInterval = 6 * time.Hour
		vocabChartDepth      = 50
	)
	refresh := search.NewVocabularyRefreshService(
		charts, vocabStore, vocabChartDepth,
	)
	a.startSimpleJob(ctx, jobs.SpellingHintsRefresh, vocabRefreshInterval, refresh.RunOnce)
}

const unreleasedRefreshInterval = 30 * time.Minute

func (a *Module) startUnreleasedRefresh(ctx context.Context, disc *search.Module) {
	if !disc.HasUnreleasedRefresh() {
		return
	}
	a.startSimpleJob(ctx, jobs.UnreleasedRefresh, unreleasedRefreshInterval, disc.RefreshDueUnreleased, "interval", unreleasedRefreshInterval.String())
}

const sourceCanaryInterval = time.Hour

func (a *Module) startSourceCanary(ctx context.Context, module *download.Module) {
	if !module.HasSourceChecks() {
		return
	}
	a.startSimpleJob(ctx, jobs.AcquisitionSourceCanary, sourceCanaryInterval, module.CheckSources,
		"interval", sourceCanaryInterval.String())
}

func (a *Module) startAcquisitionRequeue(ctx context.Context, module *download.Module) {
	requeue, interval := module.RequeueUnqueued()
	if requeue == nil {
		return
	}
	a.jobs.StartTicker(ctx, jobs.AcquisitionRequeue, interval, requeue,
		"interval", interval.String())
}

func (a *Module) startAcquisitionUpgrade(ctx context.Context, module *download.Module) {
	plan, interval := module.Upgrade()
	if plan == nil {
		return
	}
	a.jobs.StartTicker(ctx, jobs.AcquisitionUpgrade, interval, plan,
		"interval", interval.String())
}
