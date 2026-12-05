import { testQueue } from '@testing/fakes/playback/testQueue';
import { fakeOf, presentOrFail } from '@testing/typedDoubles';
import { TestQueueProvider } from '@testing/fakes/playback/TestQueueProvider';
import React from 'react';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { asTrackId, type PlaybackErrorKind } from '@shared/catalog';
import { PlaybackContext } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';

import { FullPlayer } from '@features/playback/view/FullPlayer';
import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { createRecordingPlayerNavigation } from '@testing/fakes/playback/recordingPlayerNavigation';

const navigation = createRecordingPlayerNavigation();
const FAILED_TRACK = libraryTrack();
const NEXT_TRACK = libraryTrack({ source: { kind: 'library', trackId: asTrackId('trk-2') } });

interface ErrorCommands {
  retry: jest.Mock;
  skipNext: jest.Mock;
}

function renderPlayerInError(
  Player: () => React.JSX.Element | null,
  errorKind: PlaybackErrorKind,
): ErrorCommands {
  const commands = { retry: jest.fn(), skipNext: jest.fn() };
  const value = fakeOf<PlaybackContextValue>({
    ...commands,
    status: 'error',
    track: FAILED_TRACK,
    positionMs: 0,
    durationMs: 0,
    errorMessage: 'Could not load this track',
    errorKind,
  });

  render(
    <TestQueueProvider>
      <PlaybackContext.Provider value={value}>
        <Player />
      </PlaybackContext.Provider>
    </TestQueueProvider>,
    { wrapper: navigation.wrapper },
  );
  return commands;
}

beforeEach(() => {
  testQueue.getState().setRepeatMode('off');
  testQueue.getState().loadQueue([FAILED_TRACK, NEXT_TRACK], 0, null);
});

afterEach(() => {
  testQueue.getState().clearQueue();
});

const PLAYERS = [
  { name: 'FullPlayer', Player: FullPlayer, cta: (label: string) => screen.queryByText(label) },
];

describe.each(PLAYERS)('$name — the action offered for a failed track', ({ Player, cta }) => {
  it('offers a retry for a network failure, which may succeed on a second try', () => {
    const { retry } = renderPlayerInError(Player, 'network');

    fireEvent.press(presentOrFail(cta('Retry')));

    expect(cta('Skip track')).toBeNull();
    expect(retry).toHaveBeenCalledTimes(1);
  });

  it('offers a skip instead of a retry for a track that is permanently gone', () => {
    const { skipNext } = renderPlayerInError(Player, 'not_found');

    fireEvent.press(presentOrFail(cta('Skip track')));

    expect(cta('Retry')).toBeNull();
    expect(skipNext).toHaveBeenCalledTimes(1);
  });
});

describe('FullPlayer — a permanently gone track at the end of the queue', () => {
  it('offers neither a retry nor a skip when there is nothing to skip to', () => {
    testQueue.getState().loadQueue([FAILED_TRACK], 0, null);

    renderPlayerInError(FullPlayer, 'not_found');

    expect(screen.queryByText('Retry')).toBeNull();
    expect(screen.queryByText('Skip track')).toBeNull();
  });
});

describe('FullPlayer — navigation', () => {
  beforeEach(() => {
    navigation.steps.length = 0;
  });

  it.each([
    ['Close player', 'close'],
    ['View lyrics', 'lyrics'],
    ['View queue', 'queue'],
  ])('asks the app to navigate when %s is pressed', (label, step) => {
    renderPlayerInError(FullPlayer, 'network');

    fireEvent.press(screen.getByLabelText(label));

    expect(navigation.steps).toEqual([step]);
  });
});

describe('FullPlayer — transport controls', () => {
  function renderPlaying(overrides: Partial<PlaybackContextValue>) {
    const value = fakeOf<PlaybackContextValue>({
      status: 'playing',
      track: FAILED_TRACK,
      positionMs: 30000,
      durationMs: 200000,
      errorMessage: null,
      errorKind: null,
      seekTo: jest.fn(),
      skipPrevious: jest.fn(),
      skipNext: jest.fn(),
      pause: jest.fn(),
      resume: jest.fn(),
      reorderUpcoming: jest.fn(),
      ...overrides,
    });
    render(
      <TestQueueProvider>
        <PlaybackContext.Provider value={value}>
          <FullPlayer />
        </PlaybackContext.Provider>
      </TestQueueProvider>,
      { wrapper: navigation.wrapper },
    );
    return value;
  }

  it('restarts the current track when Previous is pressed 30 seconds in', () => {
    testQueue.getState().loadQueue([NEXT_TRACK, FAILED_TRACK], 1, null);
    const controls = renderPlaying({ positionMs: 30000 });

    fireEvent.press(screen.getByLabelText('Previous track'));

    expect(controls.seekTo).toHaveBeenCalledWith(0);
    expect(controls.skipPrevious).not.toHaveBeenCalled();
  });

  it('goes back a track when Previous is pressed in the first second', () => {
    testQueue.getState().loadQueue([NEXT_TRACK, FAILED_TRACK], 1, null);
    const controls = renderPlaying({ positionMs: 1000 });

    fireEvent.press(screen.getByLabelText('Previous track'));

    expect(controls.skipPrevious).toHaveBeenCalledTimes(1);
    expect(controls.seekTo).not.toHaveBeenCalled();
  });

  it('pauses a playing track and skips to the next one', () => {
    const controls = renderPlaying({});

    fireEvent.press(screen.getByLabelText('Pause'));
    fireEvent.press(screen.getByLabelText('Next track'));

    expect(controls.pause).toHaveBeenCalledTimes(1);
    expect(controls.skipNext).toHaveBeenCalledTimes(1);
  });

  it('disables Next on the last track of the queue', () => {
    testQueue.getState().loadQueue([FAILED_TRACK], 0, null);
    const controls = renderPlaying({});

    const next = screen.getByLabelText('Next track');
    fireEvent.press(next);

    expect(next.props.accessibilityState).toEqual({ disabled: true });
    expect(controls.skipNext).not.toHaveBeenCalled();
  });

  it('shuffles the queue and cycles repeat from off to all to one', () => {
    renderPlaying({});

    fireEvent.press(screen.getByLabelText('Enable shuffle'));
    fireEvent.press(screen.getByLabelText('Repeat: off'));
    fireEvent.press(screen.getByLabelText('Repeat: all'));

    expect(testQueue.getState().shuffled).toBe(true);
    expect(testQueue.getState().repeatMode).toBe('one');
    expect(screen.getByLabelText('Repeat: one')).toBeTruthy();
  });
});
