import { testQueue } from '@testing/fakes/playback/testQueue';
import { TestQueueProvider } from '@testing/fakes/playback/TestQueueProvider';
import React from 'react';
import { fireEvent, render, screen } from '@testing-library/react-native';
import type { ReactTestInstance } from 'react-test-renderer';
import { asTrackId, type PlaybackErrorKind } from '@shared/catalog';
import { PlaybackContext } from '@features/playback/view/usePlayback';

import { MiniPlayer } from '@features/playback/view/MiniPlayer';
import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { makeIdlePlayback } from '@testing/factories';
import { setPlatformOS } from '@testing/setPlatformOS';
import { WINDOW_WIDTH, setWindowWidth } from '@testing/setWindowWidth';
import { createRecordingPlayerNavigation } from '@testing/fakes/playback/recordingPlayerNavigation';

const navigation = createRecordingPlayerNavigation();

function rendered(instance: ReactTestInstance | null): ReactTestInstance {
  if (instance === null) throw new Error('the control is not rendered');
  return instance;
}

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
  const value = makeIdlePlayback({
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
  testQueue.getState().loadQueue([FAILED_TRACK, NEXT_TRACK], 0, null);
});

afterEach(() => {
  testQueue.getState().clearQueue();
});

const PLAYERS = [
  {
    name: 'MiniPlayer',
    Player: MiniPlayer,
    cta: (label: string) => screen.queryByLabelText(label),
  },
];

describe.each(PLAYERS)('$name — the action offered for a failed track', ({ Player, cta }) => {
  it('offers a retry for a network failure, which may succeed on a second try', () => {
    const { retry } = renderPlayerInError(Player, 'network');

    fireEvent.press(rendered(cta('Retry')));

    expect(cta('Skip track')).toBeNull();
    expect(retry).toHaveBeenCalledTimes(1);
  });

  it('offers a skip instead of a retry for a track that is permanently gone', () => {
    const { skipNext } = renderPlayerInError(Player, 'not_found');

    fireEvent.press(rendered(cta('Skip track')));

    expect(cta('Retry')).toBeNull();
    expect(skipNext).toHaveBeenCalledTimes(1);
  });
});

describe('MiniPlayer — opening the full player', () => {
  it('asks the app to open the player when the bar is pressed', () => {
    navigation.steps.length = 0;
    renderPlayerInError(MiniPlayer, 'network');

    fireEvent.press(screen.getByTestId('mini-player'));

    expect(navigation.steps).toEqual(['player']);
  });
});

beforeEach(() => {
  setWindowWidth(WINDOW_WIDTH.desktop);
});

describe('MiniPlayer — hidden behind the persistent bar in wide web layout', () => {
  const RN = require('react-native');
  const NATIVE_OS: string = RN.Platform.OS;

  afterEach(() => {
    setPlatformOS(NATIVE_OS);
  });

  it('renders nothing on a wide web window even with a track playing', () => {
    setPlatformOS('web');
    const value = makeIdlePlayback({ status: 'playing', track: FAILED_TRACK });

    render(
      <TestQueueProvider>
        <PlaybackContext.Provider value={value}>
          <MiniPlayer />
        </PlaybackContext.Provider>
      </TestQueueProvider>,
      { wrapper: navigation.wrapper },
    );

    expect(screen.queryByTestId('mini-player')).toBeNull();
  });

  it('still renders on a narrow web window', () => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.phone);
    const value = makeIdlePlayback({ status: 'playing', track: FAILED_TRACK });

    render(
      <TestQueueProvider>
        <PlaybackContext.Provider value={value}>
          <MiniPlayer />
        </PlaybackContext.Provider>
      </TestQueueProvider>,
      { wrapper: navigation.wrapper },
    );

    expect(screen.getByTestId('mini-player')).toBeTruthy();
  });

  it('still renders on a wide native window', () => {
    setPlatformOS(NATIVE_OS);
    const value = makeIdlePlayback({ status: 'playing', track: FAILED_TRACK });

    render(
      <TestQueueProvider>
        <PlaybackContext.Provider value={value}>
          <MiniPlayer />
        </PlaybackContext.Provider>
      </TestQueueProvider>,
      { wrapper: navigation.wrapper },
    );

    expect(screen.getByTestId('mini-player')).toBeTruthy();
  });
});

beforeAll(() => {
  jest.useFakeTimers();
});

afterAll(() => {
  jest.useRealTimers();
});

describe('MiniPlayer — at the wide breakpoint on web', () => {
  const RN = require('react-native');
  const NATIVE_OS: string = RN.Platform.OS;

  afterEach(() => {
    setPlatformOS(NATIVE_OS);
  });

  function renderPlaying() {
    const value = makeIdlePlayback({ status: 'playing', track: FAILED_TRACK });
    render(
      <TestQueueProvider>
        <PlaybackContext.Provider value={value}>
          <MiniPlayer />
        </PlaybackContext.Provider>
      </TestQueueProvider>,
      { wrapper: navigation.wrapper },
    );
  }

  it('renders nothing at exactly 1000px on web', () => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.wideWeb);

    renderPlaying();

    expect(screen.queryByTestId('mini-player')).toBeNull();
  });

  it('still renders at 999px on web', () => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.justUnderWideWeb);

    renderPlaying();

    expect(screen.getByTestId('mini-player')).toBeTruthy();
  });

  it('still renders on a 390px phone', () => {
    setPlatformOS(NATIVE_OS);
    setWindowWidth(WINDOW_WIDTH.phone);

    renderPlaying();

    expect(screen.getByTestId('mini-player')).toBeTruthy();
  });
});
