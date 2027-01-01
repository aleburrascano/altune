package history

import "errors"

var (
	ErrHistoryClockRequired        = errors.New("history: the service requires a clock")
	ErrHistoryCollaboratorRequired = errors.New("history services need their repository, pass the absent adapter to switch it off")
	ErrHistoryIDSourceRequired     = errors.New("history: an id source is required")
)
