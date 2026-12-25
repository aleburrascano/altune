package core

import (
	"errors"
)

var (
	ErrCollaboratorRequired = errors.New("a required collaborator is missing")
	ErrInvalidSetting       = errors.New("a setting is out of range")

	ErrStaleQueueWrite       = errors.New("queue state not saved: a newer snapshot is already stored")
	ErrQueuePositionMismatch = errors.New("queue position not saved: the stored queue does not hold that track at that index")
	ErrQueueStateUnavailable = errors.New("queue state temporarily unavailable")
	ErrQueueStateStorage     = errors.New("queue state storage refused the operation")
	ErrCorruptStoredState    = errors.New("corrupt stored queue state")
	ErrQueueStateNotFound    = errors.New("no stored queue state")

	ErrIdentityStoreUnavailable = errors.New("identity store unavailable")

	ErrTrackSourceUnavailable  = errors.New("now-playing track source unavailable")
	ErrNowPlayingTrackNotFound = errors.New("now-playing track not found")
	ErrEnrichmentUnavailable   = errors.New("now-playing enrichment temporarily unavailable")
)

type ValidationKind string

const (
	KindPositionMsNegative    ValidationKind = "position_ms_negative"
	KindQueueTooLong          ValidationKind = "queue_too_long"
	KindStringTooLong         ValidationKind = "string_too_long"
	KindStringContainsNul     ValidationKind = "string_contains_nul"
	KindCurrentIdxOutOfRange  ValidationKind = "current_idx_out_of_range"
	KindCurrentTrackIdMissing ValidationKind = "current_track_id_missing"
	KindUnknownRepeatMode     ValidationKind = "unknown_repeat_mode"
	KindUnknownSourceKind     ValidationKind = "unknown_source_kind"
	KindUnrecognizedSourceId  ValidationKind = "unrecognized_source_id"
	KindMalformedTrackId      ValidationKind = "malformed_track_id"
	KindNaturalOrderMismatch  ValidationKind = "natural_order_mismatch"
)

type ValidationError struct {
	Kind ValidationKind
	msg  string
}

func newValidationError(kind ValidationKind, msg string) *ValidationError {
	return &ValidationError{Kind: kind, msg: msg}
}

func (e *ValidationError) Error() string { return e.msg }

type LyricsQueryError struct {
	reason string
}

func (e *LyricsQueryError) Error() string { return e.reason }
