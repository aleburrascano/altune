package leader_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/clock"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type noSession struct{}

func (noSession) TryAdvisoryLock(context.Context, int64) (bool, error) { return false, nil }
func (noSession) Ping(context.Context) error                           { return nil }
func (noSession) AdvisoryUnlock(context.Context, int64) error          { return nil }
func (noSession) Release()                                             {}
func (noSession) Discard(context.Context) error                        { return nil }

func TestNew_NamesTheModuleWhenItRefuses(t *testing.T) {
	locks := leader.AdaptLocks(func(context.Context) (noSession, error) { return noSession{}, errors.New("unused") })

	e, err := leader.New(leader.Deps{Locks: locks, Key: 1, Interval: time.Second, Now: nil, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.HasPrefix(err.Error(), "leader: ") || !strings.Contains(err.Error(), "an election needs a clock") {
		t.Fatalf("got (%v, %v), want a nil election and an error that starts with the module's name and says the clock is missing", e, err)
	}
}
