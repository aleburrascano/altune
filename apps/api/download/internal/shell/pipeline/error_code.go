package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
)

const (
	MaxAcquisitionAttempts = 3
)

var (
	ErrAcquisitionRetryable = errors.New("acquisition failed transiently, job released for retry")
	ErrLibraryUnavailable   = errors.New("the library could not read or write the track")
	ErrNothingToRefuse      = errors.New("the track is not pending, so the refusal left it as it was")
	ErrTrackUnreadable      = errors.New("a stored value of the track cannot be read, so retrying cannot help")
	ErrNoConfidentMatch     = errors.New("no candidate met the confidence floor")
	ErrReplaceFactMissing   = errors.New("replace: no fact identifies the current file")
	ErrAcquisitionTimedOut  = errors.New("acquisition exhausted its own time budget")
	errDeletedBeforeTheRun  = fmt.Errorf("the track was deleted before its run read it: %w", core.ErrLeaseLost)
)

func isTransientError(err error) bool {
	return core.IsSourceUnavailable(err) || errors.Is(err, ErrAcquisitionTimedOut)
}

var errAcquireBudgetSpent = errors.New("acquisition budget spent")

func ownBudgetSpent(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), errAcquireBudgetSpent)
}

func ownTimeout(ctx context.Context, err error) error {
	if !ownBudgetSpent(ctx) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrAcquisitionTimedOut, err)
}

func failureReason(err error) string {
	return string(failureCode(err))
}

func FailureCodeOf(err error) string {
	return string(failureCode(err))
}

func failureCode(err error) music.FailureCode {
	if errors.Is(err, ErrAcquisitionTimedOut) {
		return music.FailureSourceUnavailable
	}
	if isCancellation(err) {
		return music.FailureAcquisitionCancelled
	}
	if core.IsSourceUnavailable(err) {
		return music.FailureSourceUnavailable
	}
	if errors.Is(err, core.ErrSearchDegraded) {
		return music.FailureAcquisitionFailed
	}
	if errors.Is(err, ErrNoConfidentMatch) {
		return music.FailureNoConfidentMatch
	}
	var stepErr *StepError
	if !errors.As(err, &stepErr) {
		return music.FailureAcquisitionFailed
	}
	if code, ok := reasonForStep(stepErr.Step); ok {
		return code
	}
	return music.FailureAcquisitionFailed
}

func foundNoSource(err error) bool {
	switch failureCode(err) {
	case music.FailureNoMatchFound, music.FailureNoConfidentMatch, music.FailureDownloadFailed:
		return true
	case music.FailureSourceUnavailable,
		music.FailureStorageFailed,
		music.FailureAcquisitionCancelled,
		music.FailureAcquisitionFailed,
		music.FailureAcquisitionRefused:
		return false
	}
	return false
}

func noSourceHasIt(err error) bool {
	switch failureCode(err) {
	case music.FailureNoMatchFound, music.FailureNoConfidentMatch:
		return true
	case music.FailureSourceUnavailable,
		music.FailureDownloadFailed,
		music.FailureStorageFailed,
		music.FailureAcquisitionCancelled,
		music.FailureAcquisitionFailed,
		music.FailureAcquisitionRefused:
		return false
	}
	return false
}

func isCancellation(err error) bool {
	return errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded)
}

func withCancellation(ctx context.Context, err error) error {
	ctxErr := ctx.Err()
	if ctxErr == nil || errors.Is(err, ctxErr) {
		return err
	}
	return fmt.Errorf("%w (%w)", err, ctxErr)
}

func reasonForStep(step StepName) (music.FailureCode, bool) {
	switch step {
	case stepNameSearch, stepNameSelect:
		return music.FailureNoMatchFound, true
	case StepNameDownload:
		return music.FailureDownloadFailed, true
	case stepNameStore:
		return music.FailureStorageFailed, true
	case stepNameTag, stepNameUpdateTrack, stepNamePipeline:
		return "", false
	}
	return "", false
}
