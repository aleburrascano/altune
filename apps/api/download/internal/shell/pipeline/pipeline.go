package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/random"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type (
	PipelineStart struct{}
	afterSearch   struct{}
	AfterSelect   struct{}
	afterDownload struct{ Kept core.AudioCandidate }
	afterTag      struct{ Kept core.AudioCandidate }
	AfterStore    struct{ Kept core.AudioCandidate }
	afterUpdate   struct{}
)

type StepName string

const (
	stepNameSearch      StepName = "search"
	stepNameSelect      StepName = "select"
	StepNameDownload    StepName = "download"
	stepNameTag         StepName = "tag"
	stepNameStore       StepName = "store"
	stepNameUpdateTrack StepName = "update_track"
	stepNamePipeline    StepName = "pipeline"
)

type named interface {
	Name() StepName
}

type undoable interface {
	named
	Rollback(ctx context.Context, ac *AcquisitionContext) error
}

type stage[In, Out any] interface {
	undoable
	Execute(ctx context.Context, ac *AcquisitionContext, prev In) (Out, error)
}

type finalStage[In, Out any] interface {
	named
	Execute(ctx context.Context, ac *AcquisitionContext, prev In) (Out, error)
}

type Pipeline struct {
	search     stage[PipelineStart, afterSearch]
	selectBest stage[afterSearch, AfterSelect]
	download   stage[AfterSelect, afterDownload]
	tag        stage[afterDownload, afterTag]
	store      stage[afterTag, AfterStore]
	finish     func(ctx context.Context, run *pipelineRun, stored AfterStore) error
	now        clock.Func
	timeout    clock.TimeoutFunc
}

func endsAtStore(context.Context, *pipelineRun, AfterStore) error { return nil }

func (p Pipeline) withUpdateTrack(s finalStage[AfterStore, afterUpdate]) Pipeline {
	p.finish = func(ctx context.Context, run *pipelineRun, stored AfterStore) error {
		_, err := execStage(ctx, run, s, stored)
		return err
	}
	return p
}

type pendingStep struct{}

func (pendingStep) Name() StepName { return stepNamePipeline }

type StepError struct {
	Step StepName
	Err  error
}

func (e *StepError) Error() string { return fmt.Sprintf("step %s: %v", e.Step, e.Err) }
func (e *StepError) Unwrap() error { return e.Err }

type pipelineRun struct {
	ac        *AcquisitionContext
	completed []undoable
	current   named
	now       clock.Func
	timeout   clock.TimeoutFunc
}

func RunPipeline(ctx context.Context, p Pipeline, ac *AcquisitionContext) error {
	run := &pipelineRun{ac: ac, current: pendingStep{}, now: p.now, timeout: p.timeout}
	var err error
	panicked := background.SafeRun(ctx, "acquisition.pipeline_panic", func() { err = runStages(ctx, run, p) },
		"step", run, logging.KeyTrackID, ac.Track.ID.String())
	if panicked == nil {
		return err
	}
	run.rollback(ctx)
	return &StepError{Step: run.currentStep(), Err: panicked}
}

func (run *pipelineRun) currentStep() StepName {
	return run.current.Name()
}

func (run *pipelineRun) LogValue() slog.Value {
	return slog.StringValue(string(run.currentStep()))
}

func runStages(ctx context.Context, run *pipelineRun, p Pipeline) error {
	downloaded, err := searchAndDownloadAnyTier(ctx, run, p)
	logCandidateComparison(ctx, run.ac, err)
	if err != nil {
		return err
	}
	tagged, err := runStage(ctx, run, p.tag, downloaded)
	if err != nil {
		return err
	}
	stored, err := runStage(ctx, run, p.store, tagged)
	if err != nil {
		return err
	}
	return p.finish(ctx, run, stored)
}

func logCandidateComparison(ctx context.Context, ac *AcquisitionContext, downloadErr error) {
	defer background.RecoverContext(ctx, "acquisition.judge_shadow_panic", logging.KeyTrackID, ac.Track.ID.String())
	kept := matching.KeptCandidate{ProbedSeconds: ac.ProbedDuration.Seconds()}
	if downloadErr == nil {
		kept.Candidate = ac.Selected
	}
	c := matching.CompareCandidates(comparisonTarget(ac.Track), kept, ac.Candidates)
	slog.InfoContext(ctx, "acquisition.judge_shadow",
		logging.KeyTrackID, ac.Track.ID.String(),
		"pipeline_url", c.PipelineURL,
		"judge_url", c.JudgeURL,
		"judge_reason", c.Reason,
		"verdict", c.Verdict,
	)
}

func comparisonTarget(t TrackRef) matching.TitleTarget {
	return matching.TitleTarget{Title: t.Title, Artist: t.Artist, Album: t.Album, LengthSeconds: t.CatalogDuration.Seconds(), Explicit: t.CatalogExplicit}
}

func keepFirstTierOutage(fallbackErr, firstTierErr error) error {
	if fallbackErr == nil || core.IsSourceUnavailable(fallbackErr) || !core.IsSourceUnavailable(firstTierErr) {
		return fallbackErr
	}
	return fmt.Errorf("%w (first tier: %w)", fallbackErr, firstTierErr)
}

func searchAndDownloadAnyTier(ctx context.Context, run *pipelineRun, p Pipeline) (afterDownload, error) {
	ac := run.ac
	downloaded, err := searchAndDownload(ctx, run, p)
	if err == nil || ac.Pass != core.PassFallbackSkipped || ctx.Err() != nil {
		return downloaded, err
	}
	slog.InfoContext(ctx, "acquisition.first_tier_failed_trying_fallback",
		logging.KeyTrackID, ac.Track.ID.String(), logging.KeyError, redact.LogError(err))
	ac.Pass = core.PassFallbackOnly
	ac.clearCandidates()
	run.completed = nil
	downloaded, fallbackErr := searchAndDownload(ctx, run, p)
	return downloaded, keepFirstTierOutage(fallbackErr, err)
}

func searchAndDownload(ctx context.Context, run *pipelineRun, p Pipeline) (afterDownload, error) {
	searched, err := runStage(ctx, run, p.search, PipelineStart{})
	if err != nil {
		return afterDownload{}, err
	}
	selected, err := runStage(ctx, run, p.selectBest, searched)
	if err != nil {
		return afterDownload{}, err
	}
	return runStage(ctx, run, p.download, selected)
}

func runStage[In, Out any](ctx context.Context, run *pipelineRun, s stage[In, Out], prev In) (Out, error) {
	out, err := execStage(ctx, run, s, prev)
	if err != nil {
		return out, err
	}
	run.completed = append(run.completed, s)
	return out, nil
}

func announceStage(ctx context.Context, run *pipelineRun, s named) {
	ac := run.ac
	run.current = s
	ac.Job.Progress().Stage(ctx, string(s.Name()))
	if ac.Selected != nil {
		ac.Job.Progress().Source(ac.Selected.URL)
	}
	slog.InfoContext(ctx, "pipeline step starting", "step", s.Name(), logging.KeyTrackID, ac.Track.ID.String())
}

func execStage[In, Out any](ctx context.Context, run *pipelineRun, s finalStage[In, Out], prev In) (Out, error) {
	var none Out

	if ctxErr := ctx.Err(); ctxErr != nil {
		run.rollback(ctx)
		return none, fmt.Errorf("pipeline cancelled: %w", ctxErr)
	}

	announceStage(ctx, run, s)

	stageCtx, stageDone := startStage(ctx, run.ac, run.now, string(s.Name()))
	out, execErr := s.Execute(stageCtx, run.ac, prev)
	stageDone(execErr)
	if execErr != nil {
		slog.ErrorContext(ctx, "pipeline step failed",
			"step", s.Name(), logging.KeyTrackID, run.ac.Track.ID.String(), logging.KeyError, redact.LogError(execErr))
		run.rollback(ctx)
		return none, &StepError{Step: s.Name(), Err: execErr}
	}

	return out, nil
}

const rollbackBudget = 30 * time.Second

func (run *pipelineRun) rollback(ctx context.Context) {
	ac, completed := run.ac, run.completed
	rbCtx, cancel := background.DetachWith(ctx, run.timeout, rollbackBudget)
	defer cancel()
	ac.rollbackHandedOver = ac.Job.HandedOverByScheduler(ctx)

	for i := len(completed) - 1; i >= 0; i-- {
		step := completed[i]
		slog.InfoContext(rbCtx, "rolling back step", "step", step.Name())
		if err := step.Rollback(rbCtx, ac); err != nil {
			slog.ErrorContext(rbCtx, "rollback failed", "step", step.Name(), logging.KeyError, redact.LogError(err))
		}
	}
}

type CoreStepDeps struct {
	Sources    *SourceRegistry
	Tagger     ports.AudioTagger
	Store      ports.AudioWriter
	Prober     ports.AudioProber
	Identifier ports.AudioIdentifier
	Lookup     ports.RecordingLookup
	Skips      ports.VerifySkipRecorder
	Orphans    ports.OrphanedAudioRecorder
	Refs       ports.AudioRefLookup
	Sleep      clock.Sleeper
	Unit       random.Unit
	Now        clock.Func
	Timeout    clock.TimeoutFunc
	Workspace  ports.ScratchFolder
	Limit      *ConcurrencyLimit
}

func (d CoreStepDeps) downloadDeps() DownloadStepDeps {
	return DownloadStepDeps{Fetcher: d.Sources, Workspace: d.Workspace, Identifier: d.Identifier, Lookup: d.Lookup, Prober: d.Prober, Skips: d.Skips, Limit: d.Limit, Now: d.Now, Timeout: d.Timeout}
}

func (d CoreStepDeps) storeDeps() StoreStepDeps {
	return StoreStepDeps{Store: d.Store, Workspace: d.Workspace, Prober: d.Prober, Orphans: d.Orphans, Refs: d.Refs, Sleep: d.Sleep, Timeout: d.Timeout, Unit: d.Unit}
}

func CoreSteps(d CoreStepDeps, downloadSettings DownloadSettings, storeSettings StoreSettings) (Pipeline, error) {
	download, downloadErr := NewDownloadStep(d.downloadDeps(), downloadSettings)
	tag, tagErr := NewTagStep(d.Tagger)
	stored, storeErr := NewStoreStep(d.storeDeps(), storeSettings)
	if err := errors.Join(downloadErr, tagErr, storeErr); err != nil {
		return Pipeline{}, err
	}
	return Pipeline{search: NewSearchStep(d.Sources), selectBest: NewSelectStep(), download: download, tag: tag, store: stored, finish: endsAtStore, now: d.Now, timeout: d.Timeout}, nil
}

func buildCoreSteps(d CoreStepDeps, downloadSettings DownloadSettings, storeSettings StoreSettings) Pipeline {
	return Pipeline{
		search:     NewSearchStep(d.Sources),
		selectBest: NewSelectStep(),
		download:   buildDownloadStep(d.downloadDeps(), downloadSettings),
		tag:        &TagStep{tagger: d.Tagger},
		store:      buildStoreStep(d.storeDeps(), storeSettings),
		finish:     endsAtStore,
		now:        d.Now,
		timeout:    d.Timeout,
	}
}
