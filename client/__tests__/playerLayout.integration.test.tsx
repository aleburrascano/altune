import { TestPlaybackProvider } from '@testing/fakes/playback/TestPlaybackProvider';
import { QueueProvider } from '@features/playback';
import { testQueue } from '@testing/fakes/playback/testQueue';
import type { usePlayback as usePlaybackHook } from '@features/playback';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Text } from 'react-native';
import type { ReactNode } from 'react';
import { act, renderRouter, screen } from 'expo-router/testing-library';

import { makeIdlePlayback } from '@testing/factories';
import { setWindowWidth } from '@testing/setWindowWidth';
import { TestAcquisitionProvider } from '@testing/fakes/download/TestAcquisitionProvider';

import PlayerLayout from '@/app/player/_layout';
import { createRecordingPlayerNavigation } from '@testing/fakes/playback/recordingPlayerNavigation';
import { partialOf } from '@testing/typedDoubles';
import { asTrackId } from '@shared/catalog';

const { wrapper: PlayerNavigation } = createRecordingPlayerNavigation();

const { __http } = require('@testing/doubles/fetch.js');

const RN = require('react-native');
const NATIVE_OS: string = RN.Platform.OS;

const IDLE = makeIdlePlayback();

let client: QueryClient;

beforeEach(() => {
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  __http.reply('GET /v1/playlists', { status: 200, json: { items: [], total: 0 } });
});

afterEach(() => {
  RN.Platform.OS = NATIVE_OS;
  client.clear();
});

function wrapper({ children }: { children: ReactNode }) {
  return (
    <QueryClientProvider client={client}>
      <QueueProvider store={testQueue}>
        <TestPlaybackProvider value={IDLE}>
          <PlayerNavigation>{children}</PlayerNavigation>
        </TestPlaybackProvider>
      </QueueProvider>
    </QueryClientProvider>
  );
}

const ROUTES = {
  'player/_layout': PlayerLayout,
  'player/index': () => <Text>player-screen</Text>,
  'player/queue': () => <Text>queue-screen</Text>,
  'player/lyrics': () => <Text>lyrics-screen</Text>,
};

async function openPlayer(initialUrl: string, { os, width }: { os: string; width: number }) {
  RN.Platform.OS = os;
  setWindowWidth(width);
  const result = renderRouter(ROUTES, { initialUrl, wrapper });
  await act(async () => {});
  return result;
}

describe('player layout: renders no sidebar or player bar chrome on its own', () => {
  it('renders no sidebar or player bar alongside the queue page on a 1440px web window', async () => {
    await openPlayer('/player/queue', { os: 'web', width: 1440 });

    expect(screen.getByText('queue-screen')).toBeTruthy();
    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(screen.queryByTestId('player-bar')).toBeNull();
  });

  it('renders no sidebar or player bar alongside the lyrics page on a 1440px web window', async () => {
    await openPlayer('/player/lyrics', { os: 'web', width: 1440 });

    expect(screen.getByText('lyrics-screen')).toBeTruthy();
    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(screen.queryByTestId('player-bar')).toBeNull();
  });

  it('renders no sidebar or player bar around the queue page on a 999px web window', async () => {
    await openPlayer('/player/queue', { os: 'web', width: 999 });

    expect(screen.getByText('queue-screen')).toBeTruthy();
    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(screen.queryByTestId('player-bar')).toBeNull();
  });

  it('renders no sidebar or player bar around the queue page on native', async () => {
    await openPlayer('/player/queue', { os: NATIVE_OS, width: 1440 });

    expect(screen.getByText('queue-screen')).toBeTruthy();
    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(screen.queryByTestId('player-bar')).toBeNull();
  });

  it('renders no sidebar or player bar alongside the player page itself on a 1440px web window', async () => {
    await openPlayer('/player', { os: 'web', width: 1440 });

    expect(screen.getByText('player-screen')).toBeTruthy();
    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(screen.queryByTestId('player-bar')).toBeNull();
  });

  it('never shows the sidebar or player bar around the player on a native tablet 1440px wide', async () => {
    await openPlayer('/player', { os: NATIVE_OS, width: 1440 });

    expect(screen.getByText('player-screen')).toBeTruthy();
    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(screen.queryByTestId('player-bar')).toBeNull();
  });
});

describe('player layout: does not mount keyboard shortcuts on its own', () => {
  const { router } = require('expo-router');
  const TabsLayout = require('@/app/(tabs)/_layout').default;
  const LibraryLayout = require('@/app/(tabs)/library/_layout').default;
  const { Stack } = require('expo-router');
  const RootStack = () => <Stack screenOptions={{ headerShown: false }} />;

  interface KeyListener {
    type: string;
    listener: (event: unknown) => void;
  }
  const host = partialOf<{
    addEventListener?: unknown;
    removeEventListener?: unknown;
  }>(globalThis);
  let listeners: KeyListener[] = [];
  let originalAdd: unknown;
  let originalRemove: unknown;
  let rendered: { unmount: () => void } | null = null;

  beforeEach(() => {
    listeners = [];
    originalAdd = host.addEventListener;
    originalRemove = host.removeEventListener;
    host.addEventListener = (type: string, listener: (event: unknown) => void) => {
      listeners.push({ type, listener });
    };
    host.removeEventListener = (type: string, listener: (event: unknown) => void) => {
      listeners = listeners.filter((l) => !(l.type === type && l.listener === listener));
    };
  });

  afterEach(() => {
    rendered?.unmount();
    rendered = null;
    host.addEventListener = originalAdd;
    host.removeEventListener = originalRemove;
  });

  function pressSpace() {
    const event = {
      key: ' ',
      shiftKey: false,
      ctrlKey: false,
      metaKey: false,
      altKey: false,
      target: null,
      preventDefault: () => {},
    };
    act(() => {
      listeners.filter((l) => l.type === 'keydown').forEach((l) => l.listener(event));
    });
  }

  function playingControls(): ReturnType<typeof usePlaybackHook> {
    return partialOf<ReturnType<typeof usePlaybackHook>>({
      ...IDLE,
      status: 'playing',
      track: {
        source: { kind: 'library', trackId: asTrackId('trk-1') },
        title: 'A Title',
        artist: 'An Artist',
        artworkUrl: null,
      },
      positionMs: 30000,
      durationMs: 200000,
      pause: jest.fn(),
      resume: jest.fn(),
      seekTo: jest.fn(),
      skipNext: jest.fn(),
      skipPrevious: jest.fn(),
    });
  }

  async function openApp(initialUrl: string, { os, width }: { os: string; width: number }) {
    const playback = playingControls();
    RN.Platform.OS = os;
    setWindowWidth(width);
    rendered = renderRouter(
      {
        _layout: RootStack,
        ...ROUTES,
        '(tabs)/_layout': TabsLayout,
        '(tabs)/library/_layout': LibraryLayout,
        '(tabs)/library/index': () => <Text>library-screen</Text>,
      },
      {
        initialUrl,
        wrapper: ({ children }: { children: ReactNode }) => (
          <QueryClientProvider client={client}>
            <TestAcquisitionProvider>
              <QueueProvider store={testQueue}>
                <TestPlaybackProvider value={playback}>
                  <PlayerNavigation>{children}</PlayerNavigation>
                </TestPlaybackProvider>
              </QueueProvider>
            </TestAcquisitionProvider>
          </QueryClientProvider>
        ),
      },
    );
    await act(async () => {});
    return playback;
  }

  it.each([
    ['a 1440px', 1440],
    ['a 999px', 999],
  ])(
    'registers no keydown listener and never pauses on Space after opening the player from Library on %s web window',
    async (_label, width) => {
      const playback = await openApp('/library', { os: 'web', width });

      act(() => router.push('/player'));
      await act(async () => {});

      expect(listeners.filter((l) => l.type === 'keydown')).toHaveLength(0);

      pressSpace();

      expect(screen.getByText('player-screen')).toBeTruthy();
      expect(playback.pause).toHaveBeenCalledTimes(0);
    },
  );
});
