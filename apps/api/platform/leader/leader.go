package leader

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/platform/leader/internal/shell"
	"context"
	"fmt"
)

type (
	Counters  = core.Counters
	Deps      = shell.Deps
	Election  = shell.Election
	LockStore = ports.LockStore
)

func New(d Deps) (*Election, error) {
	election, err := shell.NewElection(d)
	if err != nil {
		return nil, fmt.Errorf("leader: %w", err)
	}
	return election, nil
}

func AdaptLocks[S ports.LockSession](acquire func(context.Context) (S, error)) LockStore {
	return shell.AdaptLocks(acquire)
}
