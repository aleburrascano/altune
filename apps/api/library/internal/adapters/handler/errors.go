package handler

import (
	"altune/api/library/internal/core"
	"altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"errors"
	"net/http"
)

var (
	errAudioRateLimited = apierror.NewError(apierror.CodeCatalogAudioRateLimited, "too many audio requests, try again later")
	errWriteRateLimited = apierror.NewError(apierror.CodeCatalogWriteRateLimited, "too many writes, try again later")
)

var codeOf = []struct {
	err  error
	code apierror.Code
}{
	{core.ErrTrackNotFound, apierror.CodeCatalogTrackNotFound},
	{core.ErrPlaylistNotFound, apierror.CodeCatalogPlaylistNotFound},
	{core.ErrAudioNotAvailable, apierror.CodeCatalogAudioNotAvailable},
	{core.ErrAudioTemporarilyUnavailable, apierror.CodeCatalogAudioTemporarilyDown},
	{core.ErrCatalogTemporarilyUnavailable, apierror.CodeCatalogTemporarilyDown},
	{core.ErrAudioOrphaned, apierror.CodeCatalogAudioOrphaned},
	{core.ErrStorageStalled, apierror.CodeCatalogAudioTemporarilyDown},
	{core.ErrTrackAlreadyInPlaylist, apierror.CodeCatalogTrackAlreadyInPlaylist},
	{core.ErrPlaylistFull, apierror.CodeCatalogPlaylistFull},
	{core.ErrLibraryFull, apierror.CodeCatalogLibraryFull},
	{core.ErrTooManyPlaylists, apierror.CodeCatalogTooManyPlaylists},
	{core.ErrBackfillInProgress, apierror.CodeCatalogBackfillInProgress},
	{core.ErrBackfillCoolingDown, apierror.CodeCatalogBackfillCoolingDown},
	{core.ErrTrackIDsRequired, apierror.CodeCatalogTrackIDsRequired},
	{core.ErrBatchTooLarge, apierror.CodeCatalogBatchTooLarge},
	{core.ErrInvalidTrackID, apierror.CodeCatalogInvalidTrackID},
	{core.ErrFeaturedArtistKeyRequired, apierror.CodeCatalogFeaturedArtistKeyRequired},
	{core.ErrInvalidDeezerID, apierror.CodeCatalogInvalidDeezerID},
}

type mappedError struct {
	coded *apierror.CodedError
	cause error
}

func (e *mappedError) Error() string   { return e.cause.Error() }
func (e *mappedError) Unwrap() []error { return []error{e.coded, e.cause} }

func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	httpserver.HandleServiceError(w, r, mapError(err))
}

func mapError(err error) error {
	for _, m := range codeOf {
		if errors.Is(err, m.err) {
			return &mappedError{coded: apierror.NewError(m.code, m.err.Error()), cause: err}
		}
	}
	var invalid *core.ValidationError
	if errors.As(err, &invalid) {
		return &mappedError{coded: apierror.NewError(apierror.CodeCatalogValidation, invalid.Error()), cause: err}
	}
	return err
}
