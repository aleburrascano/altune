import { testStores, playerContext } from '@features/playback/__tests__/fakes';
import { fakeOf } from '@testing/typedDoubles';
import React from 'react';
import { act, fireEvent, render, screen } from '@testing-library/react-native';

import { PlaybackContext } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';

import { PlayerOptionsSheets } from '@features/playback/view/PlayerOptionsSheets';

const SLOW_RATE = 1.25;
const FAST_RATE = 1.5;
const SLEEP_MINUTES = 30;

const WithPlayer = playerContext();

function renderSheets(setRate = jest.fn(), onClose = jest.fn()): void {
  const value = fakeOf<PlaybackContextValue>({ setRate });
  render(
    <WithPlayer>
      <PlaybackContext.Provider value={value}>
        <PlayerOptionsSheets open onClose={onClose} />
      </PlaybackContext.Provider>
    </WithPlayer>,
  );
}

function openSubmenu(testID: string): void {
  fireEvent.press(screen.getByTestId(testID));
}

afterEach(() => {
  testStores().sleep.getState().cancel();
  testStores().rate.getState().setRate(1);
  jest.useRealTimers();
});

describe('PlayerOptionsSheets', () => {
  it('shows current speed and sleep state on the root menu', () => {
    testStores().rate.getState().setRate(FAST_RATE);
    renderSheets();

    expect(screen.getByLabelText('Playback speed · 1.5×')).toBeTruthy();
    expect(screen.getByLabelText('Sleep timer · Off')).toBeTruthy();
  });

  it('navigates to the speed sheet, marks the current rate, and applies a choice', () => {
    const setRate = jest.fn();
    const onClose = jest.fn();
    renderSheets(setRate, onClose);

    openSubmenu('player-options-speed');

    expect(screen.getByTestId('player-speed-sheet').props.visible).toBe(true);
    expect(screen.queryByTestId('player-options-sheet')).toBeNull();
    expect(screen.getByLabelText('1×  ✓')).toBeTruthy();
    for (const r of [0.75, 1.25, 1.5, 1.75, 2]) {
      expect(screen.getByTestId(`player-rate-${r}`)).toBeTruthy();
    }

    fireEvent.press(screen.getByTestId('player-rate-1.25'));

    expect(testStores().rate.getState().rate).toBe(SLOW_RATE);
    expect(setRate).toHaveBeenCalledWith(1.25);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('starts a sleep timer and then offers a live countdown and turn-off', () => {
    jest.useFakeTimers();
    jest.setSystemTime(1_700_000_000_000);
    renderSheets();

    openSubmenu('player-options-sleep');
    expect(screen.getByTestId('player-sleep-sheet').props.visible).toBe(true);
    expect(screen.queryByTestId('player-sleep-off')).toBeNull();
    for (const m of [15, 30, 45, 60]) {
      expect(screen.getByLabelText(`${m} minutes`)).toBeTruthy();
    }

    fireEvent.press(screen.getByTestId('player-sleep-30'));
    expect(testStores().sleep.getState().minutes).toBe(SLEEP_MINUTES);

    act(() => {
      jest.advanceTimersByTime(10 * 60_000);
    });
    expect(screen.getByLabelText('Sleep timer · 20 min left')).toBeTruthy();
    openSubmenu('player-options-sleep');

    expect(screen.getByText('Pausing in 20 min')).toBeTruthy();

    fireEvent.press(screen.getByTestId('player-sleep-off'));
    expect(testStores().sleep.getState().endsAt).toBeNull();
  });
});
