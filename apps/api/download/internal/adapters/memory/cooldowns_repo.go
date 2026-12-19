package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"
)

var _ ports.CooldownStore = (*CooldownStore)(nil)

type cooldownKey struct {
	track ids.TrackId
	kind  core.CooldownKind
}

type CooldownStore struct {
	mu         sync.Mutex
	now        clock.Func
	admittedAt map[cooldownKey]time.Time
	tracks     map[ids.TrackId]bool
	reserveErr error
	releaseErr error
	releases   int
}

var ErrCooldownClockRequired = errors.New("the cooldown store needs a clock")

func NewCooldownStore(now clock.Func, tracks ...ids.TrackId) (*CooldownStore, error) {
	if now == nil {
		return nil, fmt.Errorf("NewCooldownStore: %w", ErrCooldownClockRequired)
	}
	s := &CooldownStore{now: now, admittedAt: map[cooldownKey]time.Time{}, tracks: map[ids.TrackId]bool{}}
	for _, id := range tracks {
		s.AddTrack(id)
	}
	return s, nil
}

func MustNewCooldownStore(now clock.Func, tracks ...ids.TrackId) *CooldownStore {
	s, err := NewCooldownStore(now, tracks...)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *CooldownStore) FailReserve(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reserveErr = err
}

func (s *CooldownStore) FailRelease(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.releaseErr = err
}

func (s *CooldownStore) AddTrack(trackID ids.TrackId) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tracks[trackID] = true
}

func (s *CooldownStore) DeleteTrack(trackID ids.TrackId) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tracks, trackID)
	maps.DeleteFunc(s.admittedAt, func(key cooldownKey, _ time.Time) bool { return key.track == trackID })
}

func (s *CooldownStore) Releases() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.releases
}

func (s *CooldownStore) Reserve(_ context.Context, trackID ids.TrackId, kind core.CooldownKind, cooldown time.Duration) (time.Time, bool, time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reserveErr; err != nil {
		return time.Time{}, false, 0, err
	}
	if kind != core.CooldownRetry && kind != core.CooldownReacquire {
		return time.Time{}, false, 0, fmt.Errorf("reserve cooldown: %w", refusedRow("unknown kind "+string(kind)))
	}
	if !s.tracks[trackID] {
		return time.Time{}, false, 0, fmt.Errorf("reserve cooldown: %w", core.ErrTrackMissing)
	}
	now, key := s.now(), cooldownKey{track: trackID, kind: kind}
	if last, held := s.admittedAt[key]; held && now.Sub(last) < cooldown {
		return time.Time{}, false, cooldown - now.Sub(last), nil
	}
	s.admittedAt[key] = now
	return now, true, 0, nil
}

func (s *CooldownStore) Release(ctx context.Context, trackID ids.TrackId, kind core.CooldownKind, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.releases++
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.releaseErr; err != nil {
		return err
	}
	key := cooldownKey{track: trackID, kind: kind}
	if last, held := s.admittedAt[key]; held && last.Equal(at) {
		delete(s.admittedAt, key)
	}
	return nil
}
