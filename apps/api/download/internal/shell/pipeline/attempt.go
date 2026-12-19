package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

type attemptStatus int

const (
	attemptRejected attemptStatus = iota
	attemptHeld
	attemptAccepted
)

type attempt struct {
	candidate    core.AudioCandidate
	filePath     string
	tmpDir       string
	verified     verificationResult
	rejection    *downloadRejection
	status       attemptStatus
	otherVersion bool
	evidence     core.AcquisitionEvidence
	confidence   float64
	format       core.SourceFormat
}

func (a attempt) muxed() bool { return a.format.ID == core.MuxedFallbackFormatID }

type heldAttempt struct {
	attempt attempt
	held    bool
}

func holding(a attempt) heldAttempt { return heldAttempt{attempt: a, held: true} }

type heldAttempts struct {
	ws         ports.ScratchFolder
	best       heldAttempt
	muxed      heldAttempt
	retryGiven bool
}

func (h *heldAttempts) muxedRetrySpent() bool {
	if !h.muxed.held {
		return false
	}
	spent := h.retryGiven
	h.retryGiven = true
	return spent
}

func (h *heldAttempts) takeMuxed() (attempt, bool) {
	muxed := h.muxed
	h.muxed = heldAttempt{}
	return muxed.attempt, muxed.held
}

func (h *heldAttempts) resolveAccepted(ctx context.Context, ac *AcquisitionContext, result attempt) (afterDownload, bool) {
	switch {
	case !result.muxed() && !h.muxed.held:
		return result.keep(ctx, ac), true
	case !result.muxed():
		return h.chooseAgainstMuxed(ctx, ac, result), true
	case !h.muxed.held:
		h.muxed = holding(result)
	default:
		removeScratch(ctx, h.ws, result.tmpDir)
	}
	return afterDownload{}, false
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
	if candidate.status != attemptHeld {
		return
	}
	if h.best.held && !candidate.beats(h.best.attempt) {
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

func (a attempt) beats(other attempt) bool {
	if a.otherVersion != other.otherVersion {
		return !a.otherVersion
	}
	return a.confidence > other.confidence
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

func (f *downloadErrors) sourceDead(candidate core.AudioCandidate) bool {
	return f.deadSources[candidate.Source]
}

func recordSourceDead(ac *AcquisitionContext, candidate core.AudioCandidate) {
	ac.recordRejection(candidate, RejectNotAttempted,
		"source reported itself unavailable earlier in this job")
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
		ac.recordRejection(c, RejectNotAttempted,
			fmt.Sprintf("skipped after %d download attempts", MaxDownloadAttempts))
	}
}

func recordImplausibleDuration(ctx context.Context, ac *AcquisitionContext, candidate core.AudioCandidate) {
	ac.recordUnmeasuredRejection(candidate, RejectDuration,
		fmt.Sprintf("search duration %.0fs vs expected %.0fs", candidate.Duration.Seconds(), ac.ExpectedLength().Seconds()))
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
	if a.status != attemptAccepted {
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
	ac.adopt(ctx, a.evidence, a.confidence)
}

func (a attempt) keep(ctx context.Context, ac *AcquisitionContext) afterDownload {
	a.applyTo(ctx, ac)
	return afterDownload{Kept: a.candidate}
}

const (
	RejectOtherVersionLengthUnknown = "other version, length unknown"
	RejectOtherVersionOffLengthFmt  = "other version %.0fs off the expected length"
)

func otherVersionLengthReason(evidence core.AcquisitionEvidence) string {
	if evidence.DurationDeltaSeconds == nil {
		return RejectOtherVersionLengthUnknown
	}
	return fmt.Sprintf(RejectOtherVersionOffLengthFmt, *evidence.DurationDeltaSeconds)
}

func judgeAttempt(t trial, filePath string, verified verificationResult) attempt {
	evidence := t.ac.buildEvidence(t.candidate, verified)
	result := attempt{
		filePath:     filePath,
		verified:     verified,
		evidence:     evidence,
		confidence:   matching.ScoreConfidence(evidence, t.ac.ExpectedLength().Seconds()),
		otherVersion: len(evidence.Qualifiers) > 0,
	}
	if result.otherVersion && !t.ac.ExpectedLength().SameRecording(verified.probed) {
		result.rejection = &downloadRejection{stage: RejectDuration, reason: otherVersionLengthReason(evidence)}
		return result
	}
	result.status = attemptAccepted
	if result.otherVersion || verified.verdict.Kind == matching.VerdictUnknown {
		result.status = attemptHeld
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
	actual music.TrackLength,
	held music.TrackLength,
) *downloadRejection {
	slog.InfoContext(ctx, "acquisition.candidate_rejected_duration",
		logging.KeyTrackID, t.ac.Track.ID.String(),
		logging.KeyURL, t.candidate.URL,
		logging.KeySource, t.candidate.Source,
		"actual_duration", actual.Seconds(),
		"expected_duration", held.Seconds(),
		"authoritative", t.ac.lengths().Resolved().Known(),
	)
	return &downloadRejection{
		stage:  RejectDuration,
		reason: fmt.Sprintf("duration %.0fs vs expected %.0fs", actual.Seconds(), held.Seconds()),
		err: fmt.Errorf("candidate %q duration %.0fs != expected %.0fs",
			t.candidate.URL, actual.Seconds(), held.Seconds()),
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
