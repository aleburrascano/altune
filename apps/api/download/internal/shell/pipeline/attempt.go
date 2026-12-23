package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

type attempt struct {
	candidate core.AudioCandidate
	filePath  string
	tmpDir    string
	verified  verificationResult
	rejection *downloadRejection
	status    attempts.Status
	standing  attempts.Standing
	evidence  core.AcquisitionEvidence
	format    core.SourceFormat
}

func (a attempt) stream() attempts.Stream { return attempts.StreamOf(a.format) }

type heldAttempt struct {
	attempt attempt
	held    bool
}

func holding(a attempt) heldAttempt { return heldAttempt{attempt: a, held: true} }

type heldAttempts struct {
	ws      ports.ScratchFolder
	best    heldAttempt
	muxed   heldAttempt
	windows attempts.FallbackWindows
}

func (h *heldAttempts) muxedRetrySpent() bool {
	return h.windows.Spent(h.fallback())
}

func (h *heldAttempts) final() attempts.Holds {
	return attempts.Holds{Fallback: h.fallback(), Best: h.best.attempt.standing, BestHeld: h.best.held}
}

func (h *heldAttempts) takeMuxed() (attempt, bool) {
	muxed := h.muxed
	h.muxed = heldAttempt{}
	return muxed.attempt, muxed.held
}

func (h *heldAttempts) resolveAccepted(ctx context.Context, ac *AcquisitionContext, result attempt) (afterDownload, bool) {
	switch attempts.MoveFor(result.stream(), h.fallback()) {
	case attempts.KeepNow:
		return result.keep(ctx, ac), true
	case attempts.WeighAgainstFallback:
		return h.chooseAgainstMuxed(ctx, ac, result), true
	case attempts.HoldAsFallback:
		h.muxed = holding(result)
	case attempts.DropFile:
		removeScratch(ctx, h.ws, result.tmpDir)
	}
	return afterDownload{}, false
}

func (h *heldAttempts) fallback() attempts.Fallback {
	if h.muxed.held {
		return attempts.FallbackHeld
	}
	return attempts.NoFallback
}

func (h *heldAttempts) chooseAgainstMuxed(ctx context.Context, ac *AcquisitionContext, audioOnly attempt) afterDownload {
	muxed, _ := h.takeMuxed()
	winner, loser := muxed, audioOnly
	if !gradeOf(ctx, ac, muxed).Beats(gradeOf(ctx, ac, audioOnly)) {
		winner, loser = audioOnly, muxed
	}
	removeScratch(ctx, h.ws, loser.tmpDir)
	return winner.keep(ctx, ac)
}

func gradeOf(ctx context.Context, ac *AcquisitionContext, a attempt) core.Grade {
	scratch := ac.Snapshot()
	a.applyTo(ctx, &scratch)
	return scratch.CollectEvidence().Grade
}

func (h *heldAttempts) offer(ctx context.Context, candidate attempt) {
	if candidate.status != attempts.Held {
		return
	}
	if h.best.held && !candidate.standing.Beats(h.best.attempt.standing) {
		removeScratch(ctx, h.ws, candidate.tmpDir)
		return
	}
	h.discard(ctx)
	h.best = holding(candidate)
}

func (h *heldAttempts) take() (attempt, bool) {
	best := h.best
	h.best = heldAttempt{}
	return best.attempt, best.held
}

func (h *heldAttempts) discard(ctx context.Context) {
	if h.muxed.held {
		removeScratch(ctx, h.ws, h.muxed.attempt.tmpDir)
		h.muxed = heldAttempt{}
	}
	if h.best.held {
		removeScratch(ctx, h.ws, h.best.attempt.tmpDir)
		h.best = heldAttempt{}
	}
}

type downloadErrors struct {
	searchUnavailable error
	noted             []error
	deadSources       map[core.SourceName]bool
}

func newDownloadErrors(searchUnavailable error) downloadErrors {
	return downloadErrors{searchUnavailable: searchUnavailable, deadSources: map[core.SourceName]bool{}}
}

func (f *downloadErrors) unavailable() error {
	for i := len(f.noted) - 1; i >= 0; i-- {
		if core.IsSourceUnavailable(f.noted[i]) {
			return f.noted[i]
		}
	}
	return f.searchUnavailable
}

func (f *downloadErrors) noteAttempt(result attempt) {
	err := result.err()
	f.note(err)
	if !core.IsSourceUnavailable(err) || result.candidate.Source == "" {
		return
	}
	f.deadSources[result.candidate.Source] = true
}

func (f *downloadErrors) note(err error) {
	if err == nil {
		return
	}
	f.noted = append(f.noted, err)
}

func (f *downloadErrors) noneAccepted(ctx context.Context) error {
	if len(f.noted) == 0 && f.unavailable() == nil {
		return fmt.Errorf("no candidate produced acceptable audio: %w", ErrNoConfidentMatch)
	}
	return f.result(ctx)
}

func (f *downloadErrors) result(ctx context.Context) error {
	unavailable := f.unavailable()
	if len(f.noted) == 0 && unavailable != nil {
		return withCancellation(ctx, fmt.Errorf("no candidate produced acceptable audio: %w", unavailable))
	}
	if len(f.noted) == 0 {
		return fmt.Errorf("no candidate produced acceptable audio")
	}
	last := f.noted[len(f.noted)-1]
	if unavailable != nil && !core.IsSourceUnavailable(last) {
		last = fmt.Errorf("%w (last failure: %w)", unavailable, last)
	}
	return withCancellation(ctx, fmt.Errorf("no candidate produced acceptable audio: %w%s", last, f.earlierErrors()))
}

func (f *downloadErrors) earlierErrors() string {
	if len(f.noted) < 2 {
		return ""
	}
	texts := make([]string, len(f.noted)-1)
	for i, err := range f.noted[:len(f.noted)-1] {
		texts[i] = err.Error()
	}
	return " (earlier failures: " + strings.Join(texts, "; ") + ")"
}

func recordNotAttempted(ac *AcquisitionContext, untried []core.AudioCandidate) {
	for _, c := range untried {
		ac.recordRejection(c, RejectNotAttempted, attempts.UntriedReason())
	}
}

func recordSkip(ctx context.Context, ac *AcquisitionContext, skip attempts.Skip) {
	switch skip.Cause {
	case attempts.SourceDead:
		ac.recordRejection(skip.Candidate, RejectNotAttempted, skip.Reason())
	case attempts.ImplausibleLength:
		recordImplausibleDuration(ctx, ac, skip)
	default:
		panic(fmt.Sprintf("unknown skip cause %d", skip.Cause))
	}
}

func recordImplausibleDuration(ctx context.Context, ac *AcquisitionContext, skip attempts.Skip) {
	candidate := skip.Candidate
	ac.recordUnmeasuredRejection(candidate, RejectDuration, skip.Reason())
	slog.InfoContext(ctx, "acquisition.candidate_skipped_duration",
		logging.KeyTrackID, ac.Track.ID.String(),
		logging.KeyURL, candidate.URL,
		logging.KeySource, candidate.Source,
		"search_duration", candidate.Duration.Seconds(),
		"expected_duration", ac.ExpectedLength().Seconds(),
	)
}

func (a attempt) err() error { return a.rejection.asError() }

func (a attempt) applyTo(ctx context.Context, ac *AcquisitionContext) {
	a.rejection.record(ac, a.candidate)
	if a.status != attempts.Accepted {
		return
	}
	sel := a.candidate
	ac.Selected = &sel
	ac.TempPath = a.filePath
	ac.SourceFormat = a.format
	ac.TempDir = a.tmpDir
	ac.DurationVerified = a.verified.durationVerified
	ac.IdentityVerified = a.verified.identityVerified
	ac.ProbedDuration = a.verified.probed
	ac.Verdict = a.verified.verdict
	ac.adopt(ctx, a.evidence, a.standing.Confidence)
}

func (a attempt) keep(ctx context.Context, ac *AcquisitionContext) afterDownload {
	a.applyTo(ctx, ac)
	return afterDownload{Kept: a.candidate}
}

func judgeAttempt(t trial, filePath string, verified verificationResult) attempt {
	evidence := t.ac.buildEvidence(t.candidate, verified)
	judged := attempts.Judge(attempts.FetchedFile{Evidence: evidence, Expected: t.ac.ExpectedLength(), Probed: verified.probed})
	result := attempt{filePath: filePath, verified: verified, evidence: evidence, status: judged.Status, standing: judged.Standing}
	if judged.Status == attempts.Refused {
		result.rejection = &downloadRejection{stage: RejectDuration, reason: judged.Refusal}
	}
	return result
}

var errFetchedNoFile = errors.New("fetcher returned no file")

func candidateError(candidate core.AudioCandidate, err error) error {
	return fmt.Errorf("download %s from %s: %w", candidate.URL, candidate.Source, err)
}

func candidateTimedOut(jobCtx, fetchCtx context.Context, candidate core.AudioCandidate, err error) error {
	if !core.RunTimedOut(jobCtx, fetchCtx) {
		return err
	}
	return &core.SourceUnavailableError{
		Source: candidate.Source,
		Err:    fmt.Errorf("candidate timed out: %s", redact.LogError(err)),
	}
}

type verificationResult struct {
	durationVerified bool
	identityVerified bool
	probed           music.TrackLength
	verdict          matching.AudioVerdict
}

type downloadRejection struct {
	stage  RejectionStage
	reason string
	err    error
}

func (r *downloadRejection) asError() error {
	if r == nil {
		return nil
	}
	return r.err
}

func (r *downloadRejection) record(ac *AcquisitionContext, candidate core.AudioCandidate) {
	if r == nil {
		return
	}
	ac.recordRejection(candidate, r.stage, r.reason)
}

func durationRejection(
	ctx context.Context,
	t trial,
	length matching.FileLength,
) *downloadRejection {
	slog.InfoContext(ctx, "acquisition.candidate_rejected_duration",
		logging.KeyTrackID, t.ac.Track.ID.String(),
		logging.KeyURL, t.candidate.URL,
		logging.KeySource, t.candidate.Source,
		"actual_duration", length.Probed.Seconds(),
		"expected_duration", length.HeldAgainst.Seconds(),
		"authoritative", t.ac.lengths().Resolved().Known(),
	)
	return &downloadRejection{
		stage:  RejectDuration,
		reason: length.Reason(),
		err: fmt.Errorf("candidate %q duration %.0fs != expected %.0fs",
			t.candidate.URL, length.Probed.Seconds(), length.HeldAgainst.Seconds()),
	}
}

func decodeRejection(
	ctx context.Context,
	t trial,
	err error,
) *downloadRejection {
	if ctx.Err() != nil {
		return &downloadRejection{
			stage:  RejectDownload,
			reason: "decode cancelled",
			err:    withCancellation(ctx, fmt.Errorf("candidate %q decode cancelled: %w", t.candidate.URL, err)),
		}
	}
	slog.WarnContext(ctx, "acquisition.candidate_rejected_undecodable",
		logging.KeyTrackID, t.ac.Track.ID.String(), logging.KeyURL, t.candidate.URL, logging.KeySource, t.candidate.Source,
		logging.KeyError, redact.LogError(err))
	return &downloadRejection{
		stage:  RejectUndecodable,
		reason: "audio failed to decode",
		err:    fmt.Errorf("candidate %q undecodable: %w", t.candidate.URL, err),
	}
}
