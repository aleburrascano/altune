package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const (
	previewSeconds = 130

	DefaultCandidateTimeout = 3 * time.Minute
)

type candidateFetcher interface {
	Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error)
	PreviewFetcherFor(candidate core.AudioCandidate) (ports.PreviewFetcher, bool)
}

type DownloadStep struct {
	identityCheck
	prober ports.AudioProber
	width  int
	floor  float64
}

const ProdVerifyWidth = 2

type DownloadStepDeps struct {
	Fetcher    candidateFetcher
	Workspace  ports.ScratchFolder
	Identifier ports.AudioIdentifier
	Lookup     ports.RecordingLookup
	Prober     ports.AudioProber
	Skips      ports.VerifySkipRecorder
	Limit      *ConcurrencyLimit
	Now        clock.Func
	Timeout    clock.TimeoutFunc
}

func NewDownloadStep(d DownloadStepDeps, settings DownloadSettings) (*DownloadStep, error) {
	const owner = "NewDownloadStep"
	if err := errors.Join(
		settings.validate(owner),
		MissingPort(owner, "fetcher", d.Fetcher),
		MissingPort(owner, "identifier", d.Identifier),
		MissingPort(owner, "recording lookup", d.Lookup),
		MissingPort(owner, "prober", d.Prober),
		MissingPort(owner, "skip recorder", d.Skips),
		MissingPort(owner, "download limit", d.Limit),
		MissingPort(owner, "clock", d.Now),
		MissingPort(owner, "timeout clock", d.Timeout),
		requireWorkspace(owner, d.Workspace),
	); err != nil {
		return nil, err
	}
	return buildDownloadStep(d, settings), nil
}

func buildDownloadStep(d DownloadStepDeps, settings DownloadSettings) *DownloadStep {
	return &DownloadStep{
		identityCheck: identityCheck{
			fetcher: d.Fetcher, workspace: d.Workspace, identifier: d.Identifier, recordingLookup: d.Lookup, now: d.Now, timeout: d.Timeout,
			factsCache: newRecordingFactsCache(d.Now, d.Timeout), limiter: d.Limit, skips: d.Skips,
			candidateTimeout: settings.CandidateTimeout, cuts: settings.Cuts,
		},
		prober: d.Prober, width: settings.VerifyWidth, floor: settings.ConfidenceFloor,
	}
}

func (s *DownloadStep) Name() StepName { return StepNameDownload }

func (s *DownloadStep) Execute(ctx context.Context, ac *AcquisitionContext, _ AfterSelect) (afterDownload, error) {
	return newAttemptWindows(s, ac).run(ctx)
}

func (s *DownloadStep) acceptHeld(ctx context.Context, ac *AcquisitionContext, holds *heldAttempts, errs *downloadErrors) (afterDownload, error) {
	switch pick := holds.final().Final(s.floor); pick {
	case attempts.KeepFallback:
		muxed, _ := holds.takeMuxed()
		return muxed.keep(ctx, ac), nil
	case attempts.NoneAccepted:
		return afterDownload{}, errs.noneAccepted(ctx)
	case attempts.BelowFloor:
		held, _ := holds.take()
		removeScratch(ctx, holds.ws, held.tmpDir)
		return afterDownload{}, fmt.Errorf("best candidate confidence %.2f is below the floor %.2f: %w",
			held.standing.Confidence, s.floor, ErrNoConfidentMatch)
	case attempts.KeepBestHold:
		held, _ := holds.take()
		held.status = attempts.Accepted
		downloaded := held.keep(ctx, ac)
		ac.BestEffort = true
		return downloaded, nil
	default:
		panic(fmt.Sprintf("unknown final pick %d", pick))
	}
}

func (s *DownloadStep) runAttempt(
	ctx context.Context,
	t trial,
	tmpDir string,
) (result attempt) {
	defer func() {
		if result.status == attempts.Refused {
			removeScratch(ctx, s.workspace, tmpDir)
		}
	}()
	result = s.attemptAudio(ctx, t, tmpDir)
	result.candidate = t.candidate
	result.tmpDir = tmpDir
	return result
}

func (s *DownloadStep) attemptAudio(
	ctx context.Context,
	t trial,
	tmpDir string,
) attempt {
	prior, rejection := s.previewIdentification(ctx, t)
	if rejection != nil {
		return attempt{rejection: rejection}
	}

	fetched, rejection := s.fetchFull(ctx, t, tmpDir)
	if rejection != nil {
		return attempt{rejection: rejection}
	}

	verified, rejection := s.verify(ctx, t, fetched.Path, prior)
	if rejection != nil {
		return attempt{filePath: fetched.Path, verified: verified, rejection: rejection}
	}
	result := judgeAttempt(t, fetched.Path, verified)
	result.format = fetched.Format
	return result
}

func (s *DownloadStep) fetchFull(
	ctx context.Context,
	t trial,
	tmpDir string,
) (core.FetchedAudio, *downloadRejection) {
	_, queued := startStage(ctx, t.ac, s.now, "download.queue")
	if err := s.limiter.Acquire(ctx); err != nil {
		queued(err)
		return core.FetchedAudio{}, &downloadRejection{stage: RejectDownload, reason: "download failed", err: err}
	}
	defer s.limiter.Release()
	queued(nil)

	fetchCtx, cancel := s.timeout(ctx, s.candidateTimeout, nil)
	defer cancel()
	fetchCtx, fetchDone := startStage(fetchCtx, t.ac, s.now, "download.full")
	fetched, err := s.fetcher.Fetch(fetchCtx, t.candidate, tmpDir)
	fetchDone(err)
	if err != nil {
		err = candidateTimedOut(ctx, fetchCtx, t.candidate, err)
		return core.FetchedAudio{}, &downloadRejection{stage: RejectDownload, reason: "download failed", err: candidateError(t.candidate, err)}
	}
	if fetched.Path == "" {
		return core.FetchedAudio{}, &downloadRejection{stage: RejectDownload, reason: "download failed", err: candidateError(t.candidate, errFetchedNoFile)}
	}
	return fetched, nil
}

func (s *DownloadStep) verify(
	ctx context.Context,
	t trial,
	filePath string,
	prior *identification,
) (verificationResult, *downloadRejection) {
	var result verificationResult

	durationVerified, probed, rejection := s.verifyDuration(ctx, t, filePath)
	if rejection != nil {
		return result, rejection
	}
	result.durationVerified = durationVerified
	result.probed = probed

	if rejection := s.verifyDecodable(ctx, t, filePath); rejection != nil {
		return result, rejection
	}

	if prior != nil {
		result.verdict = prior.verdict
		result.identityVerified = prior.identityVerified
		return result, nil
	}
	if rejection := s.identify(ctx, t, filePath, &result); rejection != nil {
		return result, rejection
	}
	if result.verdict.Judged.Kind == "" {
		result.verdict.Judged = s.judgeUnfingerprinted(t, result.probed.Seconds())
	}

	return result, nil
}

func (s *DownloadStep) verifyDuration(
	ctx context.Context,
	t trial,
	filePath string,
) (bool, music.TrackLength, *downloadRejection) {
	judge, known := t.ac.lengths().FileJudge(t.candidate)
	if !known {
		s.recordSkip(core.SkipNoDuration)
		return false, music.TrackLength{}, nil
	}
	return s.probeDuration(ctx, t, filePath, judge)
}

func (s *DownloadStep) probeDuration(
	ctx context.Context,
	t trial,
	filePath string,
	judge matching.FileJudge,
) (bool, music.TrackLength, *downloadRejection) {
	probed, err := s.prober.ProbeDuration(ctx, filePath)
	switch {
	case err != nil && (ctx.Err() != nil || errors.Is(err, core.ErrNoAudioProber)):
		return false, music.TrackLength{}, nil
	case err != nil:
		slog.WarnContext(ctx, "acquisition.probe_failed_accepting",
			logging.KeyTrackID, t.ac.Track.ID.String(), logging.KeyURL, t.candidate.URL, logging.KeySource, t.candidate.Source,
			"probed_seconds", probed.Seconds(), logging.KeyError, redact.LogError(err))
		s.recordSkip(core.SkipProbeFailed)
		return false, music.TrackLength{}, nil
	}
	if length := judge.Judge(probed); !length.Fits {
		return false, music.TrackLength{}, durationRejection(ctx, t, length)
	}
	return true, probed, nil
}

func (s *DownloadStep) verifyDecodable(
	ctx context.Context,
	t trial,
	filePath string,
) *downloadRejection {
	err := s.prober.ValidateDecodable(ctx, filePath)
	if err == nil {
		return nil
	}
	return decodeRejection(ctx, t, err)
}

func (s *DownloadStep) Rollback(ctx context.Context, ac *AcquisitionContext) error {
	switch {
	case ac.TempDir != "":
		removeScratch(ctx, s.workspace, ac.TempDir)
	case ac.TempPath != "":
		removeScratch(ctx, s.workspace, ac.TempPath)
	}
	return nil
}
