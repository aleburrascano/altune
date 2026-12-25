package wiring

import (
	"altune/api/app/internal/jobs"
	"altune/api/download"
	"altune/api/library"
	"altune/api/platform/monitoring"
	"altune/api/playback"
	"altune/api/search"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"time"
)

type jobStarter struct {
	infra
	clientEvents monitoring.ClientEventStore
	openEvents   monitoring.OpenClientEventStore
	refusalStore monitoring.RefusalStore
}

func (a *jobStarter) startSimpleJob(ctx context.Context, name jobs.Name, interval time.Duration, run func(context.Context) error, startedAttrs ...any) {
	a.jobs.StartTicker(ctx, name, interval, jobs.WarnOnFailure(name, run), startedAttrs...)
}

func (a *jobStarter) startCatalogJobs(ctx context.Context, cat catalogWiring, playbackModule *playback.Module, disc *search.Module) {
	a.startOrphanedAudioReconcile(ctx, cat.orphanedAudio, cat.audioStore)
	a.startDeletedIdentityErasure(ctx, playbackModule, disc)
	a.startSourceCanary(ctx, cat.download)
	a.startAcquisitionPrune(ctx, cat.download)
	a.startAcquisitionUpgrade(ctx, cat.download)
	a.startAcquisitionRequeue(ctx, cat.download)
	a.startPipelineEventRelay(ctx, cat.download)
}

func (a *jobStarter) startPipelineEventRelay(ctx context.Context, module *download.Module) {
	relay, interval := module.RelayPipelineEvents()
	a.jobs.StartTicker(ctx, jobs.PipelineEventRelay, interval, relay,
		"interval", interval.String())
}

const orphanedAudioReconcileInterval = 10 * time.Minute

func (a *jobStarter) startOrphanedAudioReconcile(ctx context.Context, queue library.OrphanedAudioQueue, audioStore library.AudioStore) {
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

func (a *jobStarter) startDeletedIdentityErasure(ctx context.Context, module *playback.Module, disc *search.Module) {
	a.startSimpleJob(ctx, jobs.DeletedUserDataErasure, deletedIdentityErasureInterval, func(ctx context.Context) error {
		return errors.Join(module.EraseDeletedUserData(ctx), disc.EraseDeletedUserData(ctx), monitoring.EraseClientEventsOfDeletedIdentities(ctx, a.clientEvents))
	}, "interval", deletedIdentityErasureInterval.String())
}

const discographyPruneInterval = 24 * time.Hour

func (a *jobStarter) startDiscographyPrune(ctx context.Context, disc *search.Module) {
	clientPrune := monitoring.PruneClientEvents(a.clientEvents, clock.Now)
	openPrune := monitoring.PruneOpenClientEvents(a.openEvents, clock.Now)
	refusalPrune := monitoring.PruneTelemetryRefusals(a.refusalStore, clock.Now)
	a.jobs.StartTicker(ctx, jobs.DiscographyEventPrune, discographyPruneInterval,
		func(ctx context.Context) error {
			return errors.Join(disc.PruneEvents(ctx), clientPrune(ctx), openPrune(ctx), refusalPrune(ctx))
		},
		"interval", discographyPruneInterval.String())
}

const acquisitionPruneInterval = 24 * time.Hour

func (a *jobStarter) startAcquisitionPrune(ctx context.Context, module *download.Module) {
	a.jobs.StartTicker(ctx, jobs.AcquisitionPrune, acquisitionPruneInterval,
		module.PruneAcquisitionRows, "interval", acquisitionPruneInterval.String())
}

func (a *jobStarter) startVocabularyRefresh(ctx context.Context, vocabStore search.SpellingHintsStore, charts []search.ChartProvider) {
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

func (a *jobStarter) startUnreleasedRefresh(ctx context.Context, disc *search.Module) {
	if !disc.HasUnreleasedRefresh() {
		return
	}
	a.startSimpleJob(ctx, jobs.UnreleasedRefresh, unreleasedRefreshInterval, disc.RefreshDueUnreleased, "interval", unreleasedRefreshInterval.String())
}

const sourceCanaryInterval = time.Hour

func (a *jobStarter) startSourceCanary(ctx context.Context, module *download.Module) {
	if !module.HasSourceChecks() {
		return
	}
	a.startSimpleJob(ctx, jobs.AcquisitionSourceCanary, sourceCanaryInterval, module.CheckSources,
		"interval", sourceCanaryInterval.String())
}

func (a *jobStarter) startAcquisitionRequeue(ctx context.Context, module *download.Module) {
	requeue, interval := module.RequeueUnqueued()
	if requeue == nil {
		return
	}
	a.jobs.StartTicker(ctx, jobs.AcquisitionRequeue, interval, requeue,
		"interval", interval.String())
}

func (a *jobStarter) startAcquisitionUpgrade(ctx context.Context, module *download.Module) {
	plan, interval := module.PlanUpgrades()
	if plan == nil {
		return
	}
	a.jobs.StartTicker(ctx, jobs.AcquisitionUpgrade, interval, plan,
		"interval", interval.String())
}

func (a *jobStarter) startTrainingCapture(ctx context.Context, disc *search.Module) {
	interval := a.cfg.DiscoveryCaptureInterval
	if !disc.HasTrainingCapture() || interval <= 0 {
		return
	}
	a.startSimpleJob(ctx, jobs.TrainingCapture, interval, disc.CaptureTraining, "interval", interval.String())
}

func (a *jobStarter) startSearchStoreFill(ctx context.Context, disc *search.Module) {
	interval := a.cfg.SearchStoreFillInterval
	if !disc.HasStoreFill() || interval <= 0 {
		return
	}
	a.startSimpleJob(ctx, jobs.SearchStoreFill, interval, disc.FillStore, "interval", interval.String())
}

const searchCatalogFeedInterval = time.Hour

func (a *jobStarter) startSearchCatalogFeed(ctx context.Context, disc *search.Module) {
	if !disc.HasCatalogFeed() {
		return
	}
	a.startSimpleJob(ctx, jobs.SearchCatalogFeed, searchCatalogFeedInterval, disc.FeedCatalog, "interval", searchCatalogFeedInterval.String())
}

const searchUnreleasedBuildInterval = time.Minute

func (a *jobStarter) startSearchUnreleasedBuild(ctx context.Context, disc *search.Module) {
	if !disc.HasUnreleasedBuild() {
		return
	}
	a.startSimpleJob(ctx, jobs.SearchUnreleasedBuild, searchUnreleasedBuildInterval, disc.BuildUnreleased, "interval", searchUnreleasedBuildInterval.String())
}

func (a *jobStarter) startDiscoveryBackgroundJobs(ctx context.Context, disc *search.Module) {
	a.startTrainingCapture(ctx, disc)
	a.startSearchStoreFill(ctx, disc)
	a.startSearchCatalogFeed(ctx, disc)
	a.startSearchUnreleasedBuild(ctx, disc)
	a.startUnreleasedRefresh(ctx, disc)
	a.startDiscographyPrune(ctx, disc)
	a.startVocabularyRefresh(ctx, disc.SpellingHints, disc.Charts)
}
