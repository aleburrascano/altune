package handler

import (
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	eventcore "altune/api/search/internal/core/event"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrRateLimited     = apierror.NewError(apierror.CodeDiscoveryRateLimited, "too many requests, try again later")
	errContentUnserved = apierror.NewError(apierror.CodeDiscoveryContentUnserved, "")
)

type mappedError struct {
	coded *apierror.CodedError
	cause error
}

func (e *mappedError) Error() string   { return e.cause.Error() }
func (e *mappedError) Unwrap() []error { return []error{e.coded, e.cause} }

func handleError(w http.ResponseWriter, r *http.Request, err error) {
	httpserver.HandleServiceError(w, r, MapError(err))
}

func MapError(err error) error {
	var invalidFavorite *favorite.InvalidFavoriteError
	if errors.As(err, &invalidFavorite) {
		return &mappedError{coded: apierror.NewError(apierror.CodeDiscoveryInvalidFavorite, invalidFavorite.Error()), cause: err}
	}
	var favoritesFull *favorite.FavoritesFullError
	if errors.As(err, &favoritesFull) {
		return &mappedError{coded: apierror.NewError(apierror.CodeDiscoveryFavoritesFull, favoritesFull.Error()), cause: err}
	}
	var invalidEvent *eventcore.InvalidEventError
	if errors.As(err, &invalidEvent) {
		return &mappedError{coded: apierror.NewError(apierror.CodeDiscoveryInvalidEvent, invalidEvent.Error()), cause: err}
	}
	return err
}

func findProblem(err error) error {
	coded := findCode(err)
	if coded == nil {
		return err
	}
	return &mappedError{coded: coded, cause: err}
}

func albumProblem(err error) error {
	switch {
	case errors.Is(err, album.ErrNotAnAlbum):
		return &mappedError{coded: apierror.NewError(apierror.CodeDiscoveryInvalidParam, album.ErrNotAnAlbum.Error()), cause: err}
	case errors.Is(err, album.ErrUnknownAlbum):
		return &mappedError{coded: errContentUnserved, cause: err}
	}
	return findProblem(err)
}

func artistProblem(err error) error {
	switch {
	case errors.Is(err, artist.ErrNotAChannel):
		return &mappedError{coded: apierror.NewError(apierror.CodeDiscoveryInvalidParam, artist.ErrNotAChannel.Error()), cause: err}
	case errors.Is(err, artist.ErrUnknownArtist):
		return &mappedError{coded: errContentUnserved, cause: err}
	}
	return findProblem(err)
}

func unreleasedProblem(err error) error {
	switch {
	case errors.Is(err, artist.ErrNotAChannel), errors.Is(err, unreleased.ErrLimitOutOfRange):
		return &mappedError{coded: apierror.NewError(apierror.CodeDiscoveryInvalidParam, err.Error()), cause: err}
	case errors.Is(err, unreleased.ErrStoreFailed):
		return &mappedError{coded: apierror.NewError(apierror.CodeServiceUnavailable, "the unreleased songs cannot be read now"), cause: err}
	}
	return err
}

func findCode(err error) *apierror.CodedError {
	switch {
	case errors.Is(err, find.ErrEmptyQuery):
		return apierror.NewError(apierror.CodeDiscoveryQueryRequired, "q parameter is required")
	case errors.Is(err, find.ErrQueryTooLong):
		return apierror.NewError(apierror.CodeDiscoveryInvalidParam, fmt.Sprintf("q must be at most %d characters and %d words", find.MaxSearchQueryRunes, find.MaxSearchQueryTokens))
	}
	var source *find.SourceError
	if !errors.As(err, &source) {
		return nil
	}
	switch source.Reason {
	case find.SourceTimedOut:
		return apierror.NewError(apierror.CodeDiscoveryProviderTimeout, "the music source did not answer in time")
	case find.SourceRefused:
		return apierror.NewError(apierror.CodeDiscoveryProviderRateLimited, "the music source refused for now, try again later")
	case find.SourceFailed:
		return apierror.NewError(apierror.CodeDiscoveryProviderError, "the music source failed")
	}
	return nil
}

var (
	ErrHandlerClockRequired   = errors.New("handler: the discovery handler requires a clock")
	ErrHandlerServiceRequired = errors.New("handler: the discovery handler requires every service")
)
