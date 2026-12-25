package handler

import (
	"altune/api/playback/internal/core"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"errors"
	"net/http"
	"time"
)

const queueStateRetryAfter = time.Second

var (
	errQueueRateLimited     = apierror.NewError(apierror.CodePlaybackRateLimited, "too many queue state requests, try again later")
	errLyricsRateLimited    = apierror.NewError(apierror.CodePlaybackLyricsRateLimited, "too many lyrics requests, try again later")
	errOldLyricsRateLimited = apierror.NewError(apierror.CodeDiscoveryRateLimited, "too many requests, try again later")
	errOnlyATrackHasLyrics  = apierror.NewError(apierror.CodePlaybackInvalidLyricsQuery, "kind must be track: only a track has lyrics")
)

func mapLyricsQueryError(err error, code apierror.Code) error {
	var refused *core.LyricsQueryError
	if errors.As(err, &refused) {
		return &mappedError{coded: apierror.NewError(code, refused.Error()), cause: err}
	}
	return err
}

type mappedError struct {
	coded *apierror.CodedError
	cause error
}

func (e *mappedError) Error() string   { return e.cause.Error() }
func (e *mappedError) Unwrap() []error { return []error{e.coded, e.cause} }

func writeQueueError(w http.ResponseWriter, r *http.Request, err error) {
	httpserver.HandleServiceError(w, r, mapQueueError(err))
}

func mapQueueError(err error) error {
	var invalid *core.ValidationError
	switch {
	case errors.As(err, &invalid):
		return &mappedError{coded: apierror.NewError(validationCode(invalid.Kind), invalid.Error()), cause: err}
	case errors.Is(err, core.ErrStaleQueueWrite):
		return &mappedError{coded: apierror.NewError(apierror.CodePlaybackStaleQueueWrite, core.ErrStaleQueueWrite.Error()), cause: err}
	case errors.Is(err, core.ErrQueuePositionMismatch):
		return &mappedError{coded: apierror.NewError(apierror.CodePlaybackQueuePositionMismatch, core.ErrQueuePositionMismatch.Error()), cause: err}
	case errors.Is(err, core.ErrQueueStateUnavailable):
		return &mappedError{
			coded: apierror.NewError(apierror.CodePlaybackUnavailable, core.ErrQueueStateUnavailable.Error()).WithRetryAfter(queueStateRetryAfter),
			cause: err,
		}
	}
	return err
}

func validationCode(kind core.ValidationKind) apierror.Code {
	switch kind {
	case core.KindPositionMsNegative:
		return apierror.CodePlaybackPositionMsNegative
	case core.KindQueueTooLong:
		return apierror.CodePlaybackQueueTooLong
	case core.KindStringTooLong:
		return apierror.CodePlaybackStringTooLong
	case core.KindStringContainsNul:
		return apierror.CodePlaybackStringContainsNul
	case core.KindCurrentIdxOutOfRange:
		return apierror.CodePlaybackCurrentIdxOutOfRange
	case core.KindCurrentTrackIdMissing:
		return apierror.CodePlaybackCurrentTrackIDMissing
	case core.KindUnknownRepeatMode:
		return apierror.CodePlaybackUnknownRepeatMode
	case core.KindUnknownSourceKind:
		return apierror.CodePlaybackUnknownSourceKind
	case core.KindUnrecognizedSourceId:
		return apierror.CodePlaybackUnrecognizedSourceID
	case core.KindMalformedTrackId:
		return apierror.CodePlaybackMalformedTrackID
	case core.KindNaturalOrderMismatch:
		return apierror.CodePlaybackNaturalOrderMismatch
	}
	return apierror.CodeInternal
}
