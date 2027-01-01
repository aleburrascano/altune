package core

import (
	"altune/api/shared/resilience"
	"errors"
)

var (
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
