package unreleased

import "errors"

var (
	ErrNotReady        = errors.New("the store has not linked the channel to a MusicBrainz artist and its details yet")
	ErrNotDetailed     = errors.New("the store linked the channel to a MusicBrainz artist but has not read its details")
	ErrBudgetSpent     = errors.New("fewer Genius calls are left in the window than the floor keeps")
	ErrStoreFailed     = errors.New("the unreleased store could not be read")
	ErrLimitOutOfRange = errors.New("the limit is not a whole number from 1 to 1000")
	ErrTrackerPartial  = errors.New("tracker sheet read in part")
)
