package leader

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/platform/leader/internal/shell"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"time"
)

type (
	Counters  = core.Counters
	Election  = shell.Election
	LockStore = ports.LockStore
)

type Deps struct {
	Locks     LockStore
	Key       int64
	Interval  time.Duration
	Now       clock.Func
	NewTimer  clock.TimerFunc
	NewTicker clock.TickerFunc
}

func New(d Deps) (*Election, error) {
	election, err := shell.NewElection(d.Locks, d.Key, d.Interval, d.Now, d.NewTimer, d.NewTicker)
	if err != nil {
		return nil, fmt.Errorf("leader: %w", err)
	}
	return election, nil
}

func AdaptLocks[S ports.LockSession](acquire func(context.Context) (S, error)) LockStore {
	return shell.AdaptLocks(acquire)
}
