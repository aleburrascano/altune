package core

import (
	"altune/api/shared/resilience"
	"errors"
	"fmt"
)

type InvalidFavoriteError struct{ Reason string }

func NewInvalidFavoriteError(reason string) *InvalidFavoriteError {
	return &InvalidFavoriteError{Reason: reason}
}

func (e *InvalidFavoriteError) Error() string { return e.Reason }

type FavoritesFullError struct{ Limit int }

func NewFavoritesFullError(limit int) *FavoritesFullError { return &FavoritesFullError{Limit: limit} }

func (e *FavoritesFullError) Error() string {
	return fmt.Sprintf("favorites are full: at most %d per account", e.Limit)
}

type InvalidEventError struct{ Reason string }

func NewInvalidEventError(reason string) *InvalidEventError {
	return &InvalidEventError{Reason: reason}
}

func (e *InvalidEventError) Error() string { return e.Reason }

var (
	ErrFavoritesFull                 = errors.New("favorites are full")
	ErrIdentityStoreUnavailable      = errors.New("identity store unavailable")
	ErrTrackerPartial                = errors.New("tracker sheet read in part")
	ErrProviderRateLimitQueueTimeout = resilience.ErrQueueTimeout
)

var (
	ErrActivityCollaboratorRequired     = errors.New("record event service needs its event store, activity feed and clock, pass the noop feed to switch the feed off")
	ErrFavoritesCollaboratorRequired    = errors.New("favorites services need their repository, pass the absent adapter to switch it off")
	ErrHandlerClockRequired             = errors.New("handler: the discovery handler requires a clock")
	ErrHandlerServiceRequired           = errors.New("handler: the discovery handler requires every service")
	ErrHistoryClockRequired             = errors.New("history: the service requires a clock")
	ErrHistoryCollaboratorRequired      = errors.New("history services need their repository, pass the absent adapter to switch it off")
	ErrHistoryIDSourceRequired          = errors.New("history: an id source is required")
	ErrJitterRequired                   = errors.New("ytmusic: the adapter needs a jitter source")
	ErrSleeperRequired                  = errors.New("ytmusic: the adapter needs a sleeper")
	ErrTrackerSheetCollaboratorRequired = errors.New("tracker sheet client needs its http client and index cache")
)
