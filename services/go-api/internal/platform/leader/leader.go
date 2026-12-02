package leader

import (
	"altune/go-api/internal/platform/leader/internal/domain"
	"altune/go-api/internal/platform/leader/internal/ports"
	"altune/go-api/internal/platform/leader/internal/service"
	"altune/go-api/internal/shared/clock"
	"context"
	"fmt"
	"time"
)

type (
	Counters  = domain.Counters
	Election  = service.Election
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
	election, err := service.NewElection(d.Locks, d.Key, d.Interval, d.Now, d.NewTimer, d.NewTicker)
	if err != nil {
		return nil, fmt.Errorf("leader: %w", err)
	}
	return election, nil
}

func AdaptLocks[S ports.LockSession](acquire func(context.Context) (S, error)) LockStore {
	return service.AdaptLocks(acquire)
}
