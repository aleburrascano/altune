import type { Harness } from '@features/playback/__tests__/playerHarness';
import { harnessOf, trackOf } from '@features/playback/__tests__/playerHarness';
import { load, namedRows, numbers } from '@features/playback/__tests__/sharedCases';
import {
  minutesLeft,
  nextCheckMs,
  SLEEP_MINUTES as OFFERED_SLEEP_MINUTES,
  sleepSubtitle,
} from '@features/playback/core/sleepTimer';
import { fieldsOf, numberOf } from '@shared/apiClient';
import { flushPromises } from '@testing/flushPromises';
import { describe, expect, it } from 'vitest';

const NOW = 1_000_000;

const MINUTE_MS = 60_000;
const SLEEP_MINUTES = 15;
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

describe('the shared sleep timer cases', () => {
  it('offers the same sleep lengths as every client', () => {
    const options = fieldsOf(load('sleep-timer.json').options, 'options');

    expect(OFFERED_SLEEP_MINUTES).toEqual(numbers(options.sleepMinutes, 'sleepMinutes'));
  });

  it.each(namedRows('sleep-timer.json', 'minutesLeft'))('minutes left: %s', (_name, row) => {
    const remaining = numberOf(row.remainingMs, 'remainingMs');

    expect(minutesLeft(NOW + remaining, NOW)).toBe(numberOf(row.expect, 'expect'));
  });

  it.each(namedRows('sleep-timer.json', 'nextCheckMs'))('next check: %s', (_name, row) => {
    const remaining = numberOf(row.remainingMs, 'remainingMs');

    expect(nextCheckMs(NOW + remaining, NOW)).toBe(numberOf(row.expect, 'expect'));
  });

  it('says how much is left', () => {
    expect(sleepSubtitle(SLEEP_MINUTES)).toBe('Pausing in 15 min');
    expect(sleepSubtitle(null)).toBeNull();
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
    expect(harness.timers.waiting()).toBe(0);
    harness.timers.advance(SLEEP_MINUTES * MINUTE_MS);

    expect(harness.player.getSnapshot().sleepMinutesLeft).toBeNull();
    expect(harness.engine.pauses).toEqual([]);
  });
});
