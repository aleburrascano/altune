package leader

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/platform/leader/internal/shell"
	"fmt"
)

type (
	Counters       = core.Counters
	Deps           = shell.Deps
	Election       = shell.Election
	LockKey        = core.LockKey
	LockSession    = ports.LockSession
	LockStore      = ports.LockStore
	ShutdownResult = core.ShutdownResult
)

const (
	ShutdownBudget = shell.ShutdownBudget
	LockReleased   = core.LockReleased
	LockKept       = core.LockKept
)

func New(d Deps) (*Election, error) {
	election, err := shell.NewElection(d)
	if err != nil {
		return nil, fmt.Errorf("leader: %w", err)
	}
	return election, nil
}
