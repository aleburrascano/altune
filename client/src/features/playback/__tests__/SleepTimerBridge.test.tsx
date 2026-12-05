import { testStores, playerContext } from '@features/playback/__tests__/fakes';
import { fakeOf } from '@testing/typedDoubles';
import React from 'react';
import { act, render } from '@testing-library/react-native';

import { PlaybackContext } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';

import {
  driveAppState,
  type AppStateDriver,
} from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { SleepTimerBridge } from '@features/playback/view/SleepTimerBridge';

const SLEEP_MINUTES = 30;
const MINUTES_PER_DAY = 1_440;
const LONG_SLEEP_DAYS = 30;
const EARLY_DAYS = 25;
const LATE_DAYS = 5;
const WithPlayer = playerContext();

const T0 = 1_700_000_000_000;
const MINUTE_MS = 60_000;
const HOURS_PER_DAY = 24;
const MINUTES_PER_HOUR = 60;
const THREE_HOURS = 3;
const JUMP_RESUME_MINUTES = 28;
const BACKWARD_JUMP_DAYS = 30;
const ALMOST_DONE_MINUTES = 29;
const THIRTY_MIN_MS = SLEEP_MINUTES * MINUTE_MS;

function renderBridge(pause: () => void, now: () => number): void {
  const value = fakeOf<PlaybackContextValue>({ pause });
  render(
    <WithPlayer>
      <PlaybackContext.Provider value={value}>
        <SleepTimerBridge monotonicNow={now} />
      </PlaybackContext.Provider>
    </WithPlayer>,
  );
}

let app: AppStateDriver;

beforeEach(() => {
  app = driveAppState();
});

afterEach(() => {
  testStores().sleep.getState().cancel();
  jest.useRealTimers();
  jest.restoreAllMocks();
});

describe('SleepTimerBridge under a controlled clock', () => {
  it('fires at the deadline, pausing and clearing the timer', () => {
    jest.useFakeTimers();
    let clock = T0;
    const pause = jest.fn();

    testStores().sleep.getState().start(SLEEP_MINUTES, clock, clock);
    renderBridge(pause, () => clock);

    expect(pause).not.toHaveBeenCalled();

    clock = T0 + THIRTY_MIN_MS;
    act(() => {
      jest.advanceTimersByTime(THIRTY_MIN_MS);
    });

    expect(pause).toHaveBeenCalledTimes(1);
    expect(testStores().sleep.getState().endsAt).toBeNull();
  });

  it('fires immediately when the injected clock is already past the deadline', () => {
    const pause = jest.fn();
    testStores().sleep.getState().start(SLEEP_MINUTES, T0, T0);

    renderBridge(pause, () => T0 + THIRTY_MIN_MS);

    expect(pause).toHaveBeenCalledTimes(1);
    expect(testStores().sleep.getState().endsAt).toBeNull();
  });

  it('fires when the app returns to the foreground past the deadline', () => {
    jest.useFakeTimers();
    let clock = T0;
    const pause = jest.fn();

    testStores().sleep.getState().start(SLEEP_MINUTES, clock, clock);
    renderBridge(pause, () => clock);

    act(() => app.change('active'));
    expect(pause).not.toHaveBeenCalled();

    clock = T0 + THIRTY_MIN_MS;
    act(() => app.change('background'));
    expect(pause).not.toHaveBeenCalled();
    act(() => app.change('active'));

    expect(pause).toHaveBeenCalledTimes(1);
    expect(testStores().sleep.getState().endsAt).toBeNull();
  });
});

describe('SleepTimerBridge across a system clock jump', () => {
  const DAY_MS = HOURS_PER_DAY * MINUTES_PER_HOUR * MINUTE_MS;

  function renderDefaultBridge(pause: () => void): void {
    const value = fakeOf<PlaybackContextValue>({ pause });
    render(
      <WithPlayer>
        <PlaybackContext.Provider value={value}>
          <SleepTimerBridge />
        </PlaybackContext.Provider>
      </WithPlayer>,
    );
  }

  function elapse(ms: number): void {
    act(() => {
      jest.advanceTimersByTime(ms);
    });
  }

  beforeEach(() => {
    jest.useFakeTimers();
    jest.setSystemTime(T0);
  });

  it('does not fire early when the wall clock jumps forward', () => {
    const pause = jest.fn();
    testStores().sleep.getState().start(SLEEP_MINUTES);
    renderDefaultBridge(pause);

    elapse(MINUTE_MS);
    jest.setSystemTime(Date.now() + THREE_HOURS * MINUTES_PER_HOUR * MINUTE_MS);
    act(() => app.change('active'));
    elapse(JUMP_RESUME_MINUTES * MINUTE_MS);
    expect(pause).not.toHaveBeenCalled();

    elapse(MINUTE_MS);
    expect(pause).toHaveBeenCalledTimes(1);
    expect(testStores().sleep.getState().endsAt).toBeNull();
  });

  it('still fires on time when the wall clock jumps backward', () => {
    const pause = jest.fn();
    testStores().sleep.getState().start(SLEEP_MINUTES);
    jest.setSystemTime(T0 - BACKWARD_JUMP_DAYS * DAY_MS);
    renderDefaultBridge(pause);

    elapse(ALMOST_DONE_MINUTES * MINUTE_MS);
    expect(pause).not.toHaveBeenCalled();

    elapse(MINUTE_MS);
    expect(pause).toHaveBeenCalledTimes(1);
    expect(testStores().sleep.getState().endsAt).toBeNull();
  });

  it('never arms a setTimeout beyond the safe 32-bit delay', () => {
    const pause = jest.fn();
    testStores()
      .sleep.getState()
      .start(LONG_SLEEP_DAYS * MINUTES_PER_DAY);
    renderDefaultBridge(pause);

    elapse(EARLY_DAYS * DAY_MS);
    expect(pause).not.toHaveBeenCalled();

    elapse(LATE_DAYS * DAY_MS);
    expect(pause).toHaveBeenCalledTimes(1);
  });
});
