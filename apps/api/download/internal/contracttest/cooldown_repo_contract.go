package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
	"time"
)

type CooldownUnderTest interface {
	ports.CooldownStore
	AddTrack(t *testing.T) ids.TrackId
	DeleteTrack(t *testing.T, id ids.TrackId)
	PassCooldown(t *testing.T, d time.Duration)
}

const (
	contractCooldown = time.Minute
	shortCooldown    = 10 * time.Millisecond
	pastShortWindow  = 25 * time.Millisecond
)

var neverReservedAt = time.Unix(1_700_000_000, 0).UTC()

type cooldownSlot struct {
	store   CooldownUnderTest
	trackID ids.TrackId
	kind    core.CooldownKind
}

func retrySlot(t *testing.T, s CooldownUnderTest) cooldownSlot {
	t.Helper()
	return cooldownSlot{store: s, trackID: s.AddTrack(t), kind: core.CooldownRetry}
}

func (c cooldownSlot) reserve(t *testing.T, cooldown time.Duration) (time.Time, bool, time.Duration) {
	t.Helper()
	at, ok, wait, err := c.store.Reserve(context.Background(), c.trackID, c.kind, cooldown)
	if err != nil {
		t.Fatalf("Reserve %s: %v", c.kind, err)
	}
	return at, ok, wait
}

func (c cooldownSlot) wantAdmitted(t *testing.T, cooldown time.Duration, when string) time.Time {
	t.Helper()
	at, ok, wait := c.reserve(t, cooldown)
	if !ok || at.IsZero() || wait != 0 {
		t.Fatalf("Reserve %s = (%v, %v, %v), want admitted with a time and no wait", when, at, ok, wait)
	}
	return at
}

func (c cooldownSlot) wantRefused(t *testing.T, cooldown time.Duration, when string) {
	t.Helper()
	at, ok, wait := c.reserve(t, cooldown)
	if ok || !at.IsZero() || wait <= 0 || wait > cooldown {
		t.Errorf("Reserve %s = (%v, %v, %v), want refused with 0 < wait <= %v", when, at, ok, wait, cooldown)
	}
}

func (c cooldownSlot) release(t *testing.T, at time.Time) {
	t.Helper()
	if err := c.store.Release(context.Background(), c.trackID, c.kind, at); err != nil {
		t.Fatalf("Release %s: %v", c.kind, err)
	}
}

func contractAReservationInsideTheCooldownIsRefusedWithTheWait(t *testing.T, s CooldownUnderTest) {
	slot := retrySlot(t, s)
	slot.wantAdmitted(t, contractCooldown, "the first time")
	slot.wantRefused(t, contractCooldown, "inside the cooldown")
}

func contractKindsAndTracksHaveTheirOwnCooldowns(t *testing.T, s CooldownUnderTest) {
	retry := retrySlot(t, s)
	reacquire := cooldownSlot{store: s, trackID: retry.trackID, kind: core.CooldownReacquire}
	retry.wantAdmitted(t, contractCooldown, "retry")
	reacquire.wantAdmitted(t, contractCooldown, "reacquire after a retry on the same track")
	retrySlot(t, s).wantAdmitted(t, contractCooldown, "retry on another track")
}

func contractTheCooldownEndsAndAdmitsAgainWithALaterTime(t *testing.T, s CooldownUnderTest) {
	slot := retrySlot(t, s)
	first := slot.wantAdmitted(t, shortCooldown, "the first time")
	s.PassCooldown(t, pastShortWindow)
	second := slot.wantAdmitted(t, shortCooldown, "after the cooldown")
	if !second.After(first) {
		t.Errorf("second admission at %v, want it after the first at %v", second, first)
	}
}

func contractReleasingTheCurrentReservationFreesTheSlot(t *testing.T, s CooldownUnderTest) {
	slot := retrySlot(t, s)
	at := slot.wantAdmitted(t, contractCooldown, "the first time")
	slot.release(t, at)
	slot.wantAdmitted(t, contractCooldown, "after the release")
}

func contractReleasingAStaleReservationLeavesTheNewerOne(t *testing.T, s CooldownUnderTest) {
	slot := retrySlot(t, s)
	stale := slot.wantAdmitted(t, shortCooldown, "the first time")
	s.PassCooldown(t, pastShortWindow)
	slot.wantAdmitted(t, shortCooldown, "after the cooldown")
	slot.release(t, stale)
	slot.wantRefused(t, contractCooldown, "after releasing the stale one")
}

func contractReleasingWhatWasNeverReservedIsNotAnError(t *testing.T, s CooldownUnderTest) {
	retrySlot(t, s).release(t, neverReservedAt)
}

func contractReservingForATrackThatNeverExistedSaysTheTrackIsMissing(t *testing.T, s CooldownUnderTest) {
	if _, ok, _, err := s.Reserve(context.Background(), contractIDs.NewTrackId(), core.CooldownRetry, contractCooldown); ok || !errors.Is(err, core.ErrTrackMissing) {
		t.Errorf("Reserve for a track that never existed = %v, %v, want ErrTrackMissing", ok, err)
	}
}

func contractReleasingForATrackThatNeverExistedIsNotAnError(t *testing.T, s CooldownUnderTest) {
	if err := s.Release(context.Background(), contractIDs.NewTrackId(), core.CooldownRetry, neverReservedAt); err != nil {
		t.Errorf("Release = %v, want nil", err)
	}
}

func contractReservingAnUnknownKindIsRefused(t *testing.T, s CooldownUnderTest) {
	if _, ok, _, err := s.Reserve(context.Background(), s.AddTrack(t), "unknown", contractCooldown); ok || !errors.Is(err, core.ErrRowRefused) {
		t.Errorf("Reserve of an unknown kind = %v, %v, want ErrRowRefused", ok, err)
	}
}

func contractReservingForADeletedTrackSaysTheTrackIsMissing(t *testing.T, s CooldownUnderTest) {
	id := s.AddTrack(t)
	s.DeleteTrack(t, id)
	if _, ok, _, err := s.Reserve(context.Background(), id, core.CooldownRetry, contractCooldown); ok || !errors.Is(err, core.ErrTrackMissing) {
		t.Errorf("Reserve for a deleted track = %v, %v, want ErrTrackMissing", ok, err)
	}
}

var cooldownCases = []struct {
	name string
	run  func(t *testing.T, s CooldownUnderTest)
}{
	{"a reservation inside the cooldown is refused with the wait", contractAReservationInsideTheCooldownIsRefusedWithTheWait},
	{"kinds and tracks have their own cooldowns", contractKindsAndTracksHaveTheirOwnCooldowns},
	{"the cooldown ends and admits again with a later time", contractTheCooldownEndsAndAdmitsAgainWithALaterTime},
	{"releasing the current reservation frees the slot", contractReleasingTheCurrentReservationFreesTheSlot},
	{"releasing a stale reservation leaves the newer one", contractReleasingAStaleReservationLeavesTheNewerOne},
	{"reserving for a deleted track says the track is missing", contractReservingForADeletedTrackSaysTheTrackIsMissing},
	{"releasing for a track that never existed is not an error", contractReleasingForATrackThatNeverExistedIsNotAnError},
	{"reserving for a track that never existed says the track is missing", contractReservingForATrackThatNeverExistedSaysTheTrackIsMissing},
	{"reserving an unknown kind is refused", contractReservingAnUnknownKindIsRefused},
	{"releasing what was never reserved is not an error", contractReleasingWhatWasNeverReservedIsNotAnError},
}

func CooldownContract(t *testing.T, newStore func(t *testing.T) CooldownUnderTest) {
	for _, c := range cooldownCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newStore(t)) })
	}
}
