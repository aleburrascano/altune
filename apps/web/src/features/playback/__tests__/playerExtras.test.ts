import { describe, expect, it } from 'vitest';
import { harnessOf, trackOf } from '@features/playback/__tests__/playerHarness';
import type { Harness } from '@features/playback/__tests__/playerHarness';
import { flushPromises } from '@testing/flushPromises';

const MINUTE_MS = 60_000;
const SLEEP_MINUTES = 15;
const FAST = 1.5;
const NOT_OFFERED = 9;
const QUIET = 0.4;
const TOO_LOUD = 7;
const TOO_QUIET = -1;
const FIRST_STRETCH_MINUTES = 5;
const SECOND_STRETCH_MINUTES = 10;
const LEFT_AFTER_RESTART = SLEEP_MINUTES - SECOND_STRETCH_MINUTES;
const WELL_PAST_MS = (SLEEP_MINUTES + SLEEP_MINUTES) * MINUTE_MS;

async function playing(): Promise<Harness> {
  const harness = harnessOf();
  harness.player.playTracks([trackOf('a'), trackOf('b')], 0);
  await flushPromises();
  harness.engine.emit({ type: 'playing' });
  return harness;
}

describe('playback speed', () => {
  it('starts at normal speed and passes a chosen speed to the audio', () => {
    const harness = harnessOf();
    expect(harness.player.getSnapshot().rate).toBe(1);

    harness.player.setRate(FAST);

    expect(harness.player.getSnapshot().rate).toBe(FAST);
    expect(harness.engine.rates).toEqual([FAST]);
  });

  it('ignores a speed the player does not offer', () => {
    const harness = harnessOf();

    harness.player.setRate(NOT_OFFERED);
    harness.player.setRate(Number.NaN);

    expect(harness.player.getSnapshot().rate).toBe(1);
    expect(harness.engine.rates).toEqual([]);
  });
});

describe('volume', () => {
  it('passes the volume to the audio and keeps it between 0 and 1', () => {
    const harness = harnessOf();

    harness.player.setVolume(QUIET);
    harness.player.setVolume(TOO_LOUD);
    harness.player.setVolume(TOO_QUIET);
    harness.player.setVolume(Number.NaN);

    expect(harness.engine.volumes).toEqual([QUIET, 1, 0, 0]);
    expect(harness.player.getSnapshot().volume).toBe(0);
  });
});

describe('signing out', () => {
  it('puts speed and volume back to normal and full for the next person', () => {
    const harness = harnessOf();
    harness.player.setRate(FAST);
    harness.player.setVolume(QUIET);

    harness.player.reset();

    expect(harness.player.getSnapshot()).toMatchObject({ rate: 1, volume: 1 });
    expect(harness.engine.rates.at(-1)).toBe(1);
    expect(harness.engine.volumes.at(-1)).toBe(1);
  });
});

describe('the sleep timer', () => {
  it('shows the minutes left, counting down as time passes', async () => {
    const harness = await playing();

    harness.player.startSleep(SLEEP_MINUTES);
    expect(harness.player.getSnapshot().sleepMinutesLeft).toBe(SLEEP_MINUTES);

    harness.timers.advance(MINUTE_MS + 1);
    expect(harness.player.getSnapshot().sleepMinutesLeft).toBe(SLEEP_MINUTES - 1);
  });

  it('pauses playback when the time is up and turns itself off', async () => {
    const harness = await playing();
    harness.player.startSleep(SLEEP_MINUTES);

    harness.timers.advance(SLEEP_MINUTES * MINUTE_MS - 1);
    expect(harness.player.getSnapshot().phase).toBe('playing');
    harness.timers.advance(1);

    expect(harness.player.getSnapshot()).toMatchObject({ phase: 'paused', sleepMinutesLeft: null });
    expect(harness.engine.pauses).toHaveLength(1);
  });

  it('does nothing at the deadline once cancelled', async () => {
    const harness = await playing();
    harness.player.startSleep(SLEEP_MINUTES);

    harness.player.cancelSleep();
    harness.timers.advance(WELL_PAST_MS);

    expect(harness.player.getSnapshot()).toMatchObject({
      phase: 'playing',
      sleepMinutesLeft: null,
    });
    expect(harness.engine.pauses).toEqual([]);
  });

  it('restarts from the new length when started again', async () => {
    const harness = await playing();
    harness.player.startSleep(SLEEP_MINUTES);
    harness.timers.advance(MINUTE_MS * FIRST_STRETCH_MINUTES);

    harness.player.startSleep(SLEEP_MINUTES);
    harness.timers.advance(MINUTE_MS * SECOND_STRETCH_MINUTES);

    expect(harness.player.getSnapshot()).toMatchObject({
      phase: 'playing',
      sleepMinutesLeft: LEFT_AFTER_RESTART,
    });
  });

  it('is cleared on sign out', async () => {
    const harness = await playing();
    harness.player.startSleep(SLEEP_MINUTES);

    harness.player.reset();
    harness.timers.advance(SLEEP_MINUTES * MINUTE_MS);

    expect(harness.player.getSnapshot().sleepMinutesLeft).toBeNull();
    expect(harness.engine.pauses).toEqual([]);
  });
});
