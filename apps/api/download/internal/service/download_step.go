package service

import (
	"altune/api/download/internal/domain"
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
	MaxDownloadAttempts = 8
	previewSeconds      = 130

	DefaultCandidateTimeout = 3 * time.Minute
)

type candidateFetcher interface {
	Fetch(ctx context.Context, candidate domain.AudioCandidate, outDir string) (domain.FetchedAudio, error)
	PreviewFetcherFor(candidate domain.AudioCandidate) (ports.PreviewFetcher, bool)
}

type DownloadStep struct {
	identityCheck
	prober ports.AudioProber
	width  int
	floor  float64
}

const ProdVerifyWidth = 2

func NewDownloadStep(fetcher candidateFetcher, workspace ports.ScratchFolder, identifier ports.AudioIdentifier, lookup ports.RecordingLookup, prober ports.AudioProber, skips ports.VerifySkipRecorder, limit *ConcurrencyLimit, now clock.Func, settings DownloadSettings) (*DownloadStep, error) {
	const owner = "NewDownloadStep"
	if err := errors.Join(
		settings.validate(owner),
		missingPort(owner, "fetcher", fetcher),
		missingPort(owner, "identifier", identifier),
		missingPort(owner, "recording lookup", lookup),
		missingPort(owner, "prober", prober),
		missingPort(owner, "skip recorder", skips),
		missingPort(owner, "download limit", limit),
		missingPort(owner, "clock", now),
		requireWorkspace(owner, workspace),
	); err != nil {
		return nil, err
	}
	return buildDownloadStep(fetcher, workspace, identifier, lookup, prober, skips, limit, now, settings), nil
}

func buildDownloadStep(fetcher candidateFetcher, workspace ports.ScratchFolder, identifier ports.AudioIdentifier, lookup ports.RecordingLookup, prober ports.AudioProber, skips ports.VerifySkipRecorder, limit *ConcurrencyLimit, now clock.Func, settings DownloadSettings) *DownloadStep {
	return &DownloadStep{
		identityCheck: identityCheck{
			fetcher: fetcher, workspace: workspace, identifier: identifier, recordingLookup: lookup, now: now,
			factsCache: newRecordingFactsCache(now), limiter: limit, skips: skips,
			candidateTimeout: settings.CandidateTimeout, cuts: settings.Cuts,
		},
		prober: prober, width: settings.VerifyWidth, floor: settings.ConfidenceFloor,
	}
}

func (s *DownloadStep) Name() StepName { return StepNameDownload }

func (s *DownloadStep) Execute(ctx context.Context, ac *AcquisitionContext, _ AfterSelect) (afterDownload, error) {
	return (&attemptWindows{step: s}).executeWindowed(ctx, ac)
}

func (s *DownloadStep) settle(ctx context.Context, ac *AcquisitionContext, holds *holdBook, failures *downloadFailures) (afterDownload, error) {
	if muxed, ok := holds.takeMuxed(); ok {
		return muxed.keep(ctx, ac), nil
	}
	held, ok := holds.take()
	if !ok {
		return afterDownload{}, failures.noneAccepted(ctx)
	}
	if held.confidence < s.floor {
		removeScratch(ctx, holds.ws, held.tmpDir)
		return afterDownload{}, fmt.Errorf("best candidate confidence %.2f is below the floor %.2f: %w",
			held.confidence, s.floor, ErrNoConfidentMatch)
	}
	held.status = attemptAccepted
	downloaded := held.keep(ctx, ac)
	ac.BestEffort = true
	return downloaded, nil
}

func (s *DownloadStep) runAttempt(
	ctx context.Context,
	ac *AcquisitionContext,
	candidate domain.AudioCandidate,
	tmpDir string,
) (result attempt) {
	defer func() {
		if result.status == attemptRejected {
			removeScratch(ctx, s.workspace, tmpDir)
		}
	}()
	result = s.attemptAudio(ctx, ac, candidate, tmpDir)
	result.candidate = candidate
	result.tmpDir = tmpDir
	return result
}

func (s *DownloadStep) attemptAudio(
	ctx context.Context,
	ac *AcquisitionContext,
	candidate domain.AudioCandidate,
	tmpDir string,
) attempt {
	prior, rejection := s.previewIdentification(ctx, ac, candidate)
	if rejection != nil {
		return attempt{rejection: rejection}
	}

	fetched, rejection := s.fetchFull(ctx, ac, candidate, tmpDir)
	if rejection != nil {
		return attempt{rejection: rejection}
	}

	verified, rejection := s.verify(ctx, ac, candidate, fetched.Path, prior)
	if rejection != nil {
		return attempt{filePath: fetched.Path, verified: verified, rejection: rejection}
	}
	result := judgeAttempt(ac, candidate, fetched.Path, verified)
	result.format = fetched.Format
	return result
}

func (s *DownloadStep) fetchFull(
	ctx context.Context,
	ac *AcquisitionContext,
	candidate domain.AudioCandidate,
	tmpDir string,
) (domain.FetchedAudio, *downloadRejection) {
	_, queued := startStage(ctx, ac, s.now, "download.queue")
	if err := s.limiter.Acquire(ctx); err != nil {
		queued(err)
		return domain.FetchedAudio{}, &downloadRejection{stage: RejectDownload, reason: "download failed", err: err}
	}
	defer s.limiter.Release()
	queued(nil)

	fetchCtx, cancel := context.WithTimeout(ctx, s.candidateTimeout)
	defer cancel()
	fetchCtx, fetchDone := startStage(fetchCtx, ac, s.now, "download.full")
	fetched, err := s.fetcher.Fetch(fetchCtx, candidate, tmpDir)
	fetchDone(err)
	if err != nil {
		err = candidateTimedOut(ctx, fetchCtx, candidate, err)
		slog.WarnContext(ctx, "acquisition.candidate_download_failed",
			logging.KeyTrackID, ac.Track.ID, "url", candidate.URL, "source", candidate.Source,
			logging.KeyError, redact.LogError(err))
		return domain.FetchedAudio{}, &downloadRejection{stage: RejectDownload, reason: "download failed", err: err}
	}
	if fetched.Path == "" {
		slog.WarnContext(ctx, "acquisition.candidate_download_no_file",
			logging.KeyTrackID, ac.Track.ID, "url", candidate.URL, "source", candidate.Source)
		return domain.FetchedAudio{}, &downloadRejection{stage: RejectDownload, reason: "download failed", err: errFetchedNoFile}
	}
	return fetched, nil
}

func (s *DownloadStep) verify(
	ctx context.Context,
	ac *AcquisitionContext,
	candidate domain.AudioCandidate,
	filePath string,
	prior *identification,
) (verificationResult, *downloadRejection) {
	var result verificationResult

	duration, probed, rejection := s.verifyDuration(ctx, ac, candidate, filePath)
	if rejection != nil {
		return result, rejection
	}
	result.duration = duration
	result.probed = probed

	if rejection := s.verifyDecodable(ctx, ac, candidate, filePath); rejection != nil {
		return result, rejection
	}

	if prior != nil {
		result.verdict = prior.verdict
		result.identity = prior.identity
		return result, nil
	}
	if rejection := s.identify(ctx, ac, candidate, filePath, &result); rejection != nil {
		return result, rejection
	}
	if result.verdict.Judged.Kind == "" {
		result.verdict.Judged = s.judgeUnfingerprinted(ac, result.probed.Seconds(), sourceOf(ac, candidate))
	}

	return result, nil
}

func (s *DownloadStep) verifyDuration(
	ctx context.Context,
	ac *AcquisitionContext,
	candidate domain.AudioCandidate,
	filePath string,
) (bool, music.TrackLength, *downloadRejection) {
	judge, known := ac.lengths().FileJudge(candidate)
	if !known {
		s.recordSkip(domain.SkipNoDuration)
		return false, music.TrackLength{}, nil
	}
	return s.probeDuration(ctx, ac, candidate, filePath, judge)
}

func (s *DownloadStep) probeDuration(
	ctx context.Context,
	ac *AcquisitionContext,
	candidate domain.AudioCandidate,
	filePath string,
	judge FileJudge,
) (bool, music.TrackLength, *downloadRejection) {
	probed, err := s.prober.ProbeDuration(ctx, filePath)
	switch {
	case err != nil && (ctx.Err() != nil || errors.Is(err, domain.ErrNoAudioProber)):
		return false, music.TrackLength{}, nil
	case err != nil:
		slog.WarnContext(ctx, "acquisition.probe_failed_accepting",
			logging.KeyTrackID, ac.Track.ID, "url", candidate.URL, "source", candidate.Source,
			"probed_seconds", probed.Seconds(), logging.KeyError, redact.LogError(err))
		s.recordSkip(domain.SkipProbeFailed)
		return false, music.TrackLength{}, nil
	}
	if acceptable, held := judge.Judge(probed); !acceptable {
		return false, music.TrackLength{}, durationRejection(ctx, ac, candidate, probed, held)
	}
	return true, probed, nil
}

func (s *DownloadStep) verifyDecodable(
	ctx context.Context,
	ac *AcquisitionContext,
	candidate domain.AudioCandidate,
	filePath string,
) *downloadRejection {
	err := s.prober.ValidateDecodable(ctx, filePath)
	if err == nil {
		return nil
	}
	return decodeRejection(ctx, ac, candidate, err)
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
