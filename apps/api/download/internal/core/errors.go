package core

import (
	"altune/api/shared/music"
	"errors"
	"fmt"
)

type ErrorKind int

const (
	KindNotFound ErrorKind = iota + 1
	KindConflict
	KindInvalid
	KindUnavailable
	KindRateLimited
)

type KindedError struct {
	kind ErrorKind
	text string
}

func newKindedError(kind ErrorKind, text string) *KindedError {
	return &KindedError{kind: kind, text: text}
}

func (e *KindedError) Error() string { return e.text }

func (e *KindedError) Kind() ErrorKind { return e.kind }

func KindOf(err error) (ErrorKind, bool) {
	var kinded interface {
		error
		Kind() ErrorKind
	}
	if errors.As(err, &kinded) {
		return kinded.Kind(), true
	}
	if errors.Is(err, ErrIllegalTransition) {
		return KindConflict, true
	}
	return 0, false
}

var (
	ErrRetryNotFailed    = newKindedError(KindConflict, "track is not in failed state")
	ErrCooldownActive    = newKindedError(KindRateLimited, "cooldown active, try again later")
	ErrReacquireNotReady = newKindedError(KindConflict, "track has no audio to replace")
	ErrTrackJobInFlight  = newKindedError(KindConflict, "another acquisition for this track is already running, try again later")
	ErrSchedulerShutdown = newKindedError(KindUnavailable, "acquisition is shutting down, try again later")
	ErrAcquisitionPaused = newKindedError(KindUnavailable, "acquisition is paused, try again later")
)

var (
	ErrLeaseLost        = newKindedError(KindConflict, "acquisition lease lost")
	ErrNoJobAvailable   = newKindedError(KindNotFound, "no acquisition job available")
	ErrJobKindConflict  = newKindedError(KindConflict, "acquisition job of a different kind is already in flight")
	ErrSearchDegraded   = newKindedError(KindUnavailable, "search degraded: a query or source failed and nothing was found")
	ErrEmptyFingerprint = newKindedError(KindInvalid, "fpcalc: empty fingerprint")

	ErrIdentifyThrottled = newKindedError(KindUnavailable, "acoustid: throttled")
	ErrStoreUnavailable  = newKindedError(KindUnavailable, "the download store is unavailable, try again later")

	ErrIllegalTransition = music.ErrIllegalAcquisitionTransition
	ErrTrackNotFound     = newKindedError(KindNotFound, "track not found")
	ErrTrackMissing      = newKindedError(KindNotFound, "the track was deleted before the write")
	ErrRowRefused        = newKindedError(KindInvalid, "a value breaks a rule of the download store")

	ErrNoAudioIdentifier   = newKindedError(KindUnavailable, "no audio identifier is wired")
	ErrNoAudioProber       = newKindedError(KindUnavailable, "no audio prober is wired")
	ErrNoStoredAudioReader = newKindedError(KindUnavailable, "no stored-audio reader is wired")
)

type SourceUnavailableError struct {
	Source SourceName
	Err    error
}

func (e *SourceUnavailableError) Error() string {
	return fmt.Sprintf("source %s unavailable: %v", e.Source, e.Err)
}

func (e *SourceUnavailableError) Unwrap() error { return e.Err }

func (e *SourceUnavailableError) Kind() ErrorKind { return KindUnavailable }

func IsSourceUnavailable(err error) bool {
	var unavailable *SourceUnavailableError
	return errors.As(err, &unavailable)
}
