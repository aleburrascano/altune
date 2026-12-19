package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/ids"
	"errors"
	"testing"
	"time"
)

type trackedCooldowns struct {
	*memory.CooldownStore
	clock *clocktest.Manual
}

func (c trackedCooldowns) AddTrack(*testing.T) ids.TrackId {
	id := ids.NewTrackId()
	c.CooldownStore.AddTrack(id)
	return id
}

func (c trackedCooldowns) DeleteTrack(_ *testing.T, id ids.TrackId) { c.CooldownStore.DeleteTrack(id) }

func (c trackedCooldowns) PassCooldown(_ *testing.T, d time.Duration) { c.clock.Advance(d) }

func TestCooldownStore_KeepsTheCooldownContract(t *testing.T) {
	contracttest.CooldownContract(t, func(*testing.T) contracttest.CooldownUnderTest {
		manual := clocktest.NewManual(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
		return trackedCooldowns{CooldownStore: memory.MustNewCooldownStore(manual.Func()), clock: manual}
	})
}

func TestNewCooldownStore_RefusesAMissingClock(t *testing.T) {
	store, err := memory.NewCooldownStore(nil)

	if store != nil || !errors.Is(err, memory.ErrCooldownClockRequired) {
		t.Fatalf("got (%v, %v), want no store and ErrCooldownClockRequired", store, err)
	}
}
