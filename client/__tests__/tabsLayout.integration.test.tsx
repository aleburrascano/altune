import { TestPlaybackProvider } from '@testing/fakes/player/TestPlaybackProvider';
import { QueueProvider } from '@features/queue';
import { testQueue } from '@testing/fakes/queue/testQueue';
import type { usePlayback as usePlaybackHook } from '@features/player';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Text } from 'react-native';
import type { ReactNode } from 'react';
import { act, renderRouter, screen, within } from 'expo-router/testing-library';

import { makeIdlePlayback } from '@testing/factories';
import { setWindowWidth } from '@testing/setWindowWidth';
import { installAuthClient } from '@shared/auth';
import { asTrackId } from '@shared/catalog';
import TabsLayout from '@/app/(tabs)/_layout';
import DiscoverLayout from '@/app/(tabs)/discover/_layout';
import LibraryLayout from '@/app/(tabs)/library/_layout';
import SettingsLayout from '@/app/(tabs)/settings/_layout';
import { authClientOver } from '@testing/fakeAuthClient';
import { setPlatformOS } from '@testing/setPlatformOS';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import { createRecordingPlayerNavigation } from '@testing/fakes/player/recordingPlayerNavigation';
import { partialOf } from '@testing/typedDoubles';

const { wrapper: PlayerNavigation } = createRecordingPlayerNavigation();

const { __http } = require('@testing/doubles/fetch.js');

const RN = require('react-native');
const NATIVE_OS: string = RN.Platform.OS;

const IDLE = makeIdlePlayback();

let client: QueryClient;

beforeEach(() => {
  installAuthClient(
    authClientOver({
      getSession: async () => ({ data: { session: { access_token: 'tok' } }, error: null }),
      onAuthStateChange: () => ({ data: { subscription: { unsubscribe: () => undefined } } }),
    }),
  );
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
});

afterEach(() => {
  setPlatformOS(NATIVE_OS);
  client.clear();
});

function wrapper({ children }: { children: ReactNode }) {
  return (
    <QueryClientProvider client={client}>
      <TestAcquisitionProvider>
        <QueueProvider store={testQueue}>
          <TestPlaybackProvider value={IDLE}>
            <PlayerNavigation>{children}</PlayerNavigation>
          </TestPlaybackProvider>
        </QueueProvider>
      </TestAcquisitionProvider>
    </QueryClientProvider>
  );
}

const ROUTES = {
  '(tabs)/_layout': TabsLayout,
  '(tabs)/discover/_layout': DiscoverLayout,
  '(tabs)/library/_layout': LibraryLayout,
  '(tabs)/settings/_layout': SettingsLayout,
  '(tabs)/discover/index': () => <Text>discover-screen</Text>,
  '(tabs)/library/index': () => <Text>library-screen</Text>,
  '(tabs)/library/playlist/[id]': () => <Text>playlist-screen</Text>,
  '(tabs)/settings/index': () => <Text>settings-screen</Text>,
};

async function openTabs(
  initialUrl: string,
  { os, width, playlists = [] }: { os: string; width: number; playlists?: unknown[] },
) {
  __http.reply('GET /v1/playlists', {
    status: 200,
    json: { items: playlists, total: playlists.length },
  });
  setPlatformOS(os);
  setWindowWidth(width);
  const result = renderRouter(ROUTES, { initialUrl, wrapper });
  await act(async () => {});
  return result;
}

function bottomBarButtons(label: string) {
  const sidebar = screen.queryByTestId('sidebar');
  const inSidebar =
    sidebar === null ? [] : within(sidebar).queryAllByRole('button', { name: label });
  return screen.queryAllByRole('button', { name: label }).filter((b) => !inSidebar.includes(b));
}

describe('tabs layout: hides its own bottom tab bar in a wide web window, shows it otherwise', () => {
  it('hides its own bottom tab bar on a 1440px web window', async () => {
    await openTabs('/library', { os: 'web', width: 1440 });

    expect(bottomBarButtons('Discover')).toHaveLength(0);
    expect(bottomBarButtons('Library')).toHaveLength(0);
    expect(bottomBarButtons('Settings')).toHaveLength(0);
  });

  it('hides its own bottom tab bar at exactly 1000px on web', async () => {
    await openTabs('/library', { os: 'web', width: 1000 });

    expect(bottomBarButtons('Library')).toHaveLength(0);
  });

  it('keeps the bottom tab bar and renders no sidebar chrome of its own on a 999px web window', async () => {
    await openTabs('/library', { os: 'web', width: 999 });

    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(bottomBarButtons('Discover')).toHaveLength(1);
    expect(bottomBarButtons('Library')).toHaveLength(1);
    expect(bottomBarButtons('Settings')).toHaveLength(1);
  });

  it('keeps the bottom tab bar and renders no sidebar chrome of its own on a 390px phone', async () => {
    await openTabs('/library', { os: NATIVE_OS, width: 390 });

    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(bottomBarButtons('Library')).toHaveLength(1);
  });

  it('highlights the Library tab on a playlist opened under Library on a phone', async () => {
    await openTabs('/library/playlist/42', { os: NATIVE_OS, width: 390 });

    expect(screen.getByText('playlist-screen')).toBeTruthy();
    expect(bottomBarButtons('Library')[0].props.accessibilityState).toEqual({ selected: true });
    expect(bottomBarButtons('Discover')[0].props.accessibilityState).toEqual({ selected: false });
  });

  it('renders no sidebar chrome of its own on a playlist route on a 1440px web window', async () => {
    await openTabs('/library/playlist/42', { os: 'web', width: 1440 });

    expect(screen.getByText('playlist-screen')).toBeTruthy();
    expect(screen.queryByTestId('sidebar')).toBeNull();
  });
});

describe('tabs layout: the sidebar is web-only, whatever the native width', () => {
  it('keeps the bottom tab bar and no sidebar on a native tablet 1440px wide', async () => {
    await openTabs('/library', { os: NATIVE_OS, width: 1440 });

    expect(screen.queryByTestId('sidebar')).toBeNull();
    expect(bottomBarButtons('Discover')).toHaveLength(1);
    expect(bottomBarButtons('Library')).toHaveLength(1);
    expect(bottomBarButtons('Settings')).toHaveLength(1);
  });
});

function playingFixture(): ReturnType<typeof usePlaybackHook> {
  return partialOf<ReturnType<typeof usePlaybackHook>>({
    status: 'playing',
    track: {
      source: { kind: 'library', trackId: asTrackId('trk-1') },
      title: 'A Title',
      artist: 'An Artist',
      artworkUrl: null,
    },
    positionMs: 0,
    durationMs: 0,
    errorMessage: null,
    errorKind: null,
    play: jest.fn(),
    startQueue: jest.fn(),
    skipToQueueIndex: jest.fn(),
    reorderUpcoming: jest.fn(),
    appendToQueue: jest.fn(),
    insertNext: jest.fn(),
    skipNext: jest.fn(),
    skipPrevious: jest.fn(),
    removeQueueIndex: jest.fn(),
    pause: jest.fn(),
    resume: jest.fn(),
    seekTo: jest.fn(),
    setRate: jest.fn(),
    stop: jest.fn(),
    retry: jest.fn(),
  });
}

async function openTabsPlaying(
  initialUrl: string,
  {
    os,
    width,
    playback,
  }: { os: string; width: number; playback: ReturnType<typeof usePlaybackHook> },
) {
  __http.reply('GET /v1/playlists', { status: 200, json: { items: [], total: 0 } });
  setPlatformOS(os);
  setWindowWidth(width);
  const result = renderRouter(ROUTES, {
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
  });
  await act(async () => {});
  return result;
}

describe('tabs layout: hides its own mini player in wide web layout, shows it otherwise', () => {
  it('hides the mini player on a 1440px web window', async () => {
    await openTabsPlaying('/library', { os: 'web', width: 1440, playback: playingFixture() });

    expect(screen.queryByTestId('mini-player')).toBeNull();
  });

  it('shows the mini player and no player bar of its own on a 999px web window', async () => {
    await openTabsPlaying('/library', { os: 'web', width: 999, playback: playingFixture() });

    expect(screen.queryByTestId('player-bar')).toBeNull();
    expect(screen.getByTestId('mini-player')).toBeTruthy();
  });

  it('shows the mini player and no player bar of its own on native, whatever the width', async () => {
    await openTabsPlaying('/library', { os: NATIVE_OS, width: 1440, playback: playingFixture() });

    expect(screen.queryByTestId('player-bar')).toBeNull();
    expect(screen.getByTestId('mini-player')).toBeTruthy();
  });
});

function keydownListenerAdds(addListener: jest.Mock): unknown[][] {
  return addListener.mock.calls.filter(([type]) => type === 'keydown');
}

describe('tabs layout: does not mount the web keyboard shortcuts on its own', () => {
  const addListener = jest.fn();

  beforeEach(() => {
    addListener.mockClear();
    Object.assign(window, { addEventListener: addListener, removeEventListener: jest.fn() });
  });

  afterAll(() => {
    Reflect.deleteProperty(window, 'addEventListener');
    Reflect.deleteProperty(window, 'removeEventListener');
  });

  it('registers no keydown listener on a wide web window', async () => {
    await openTabsPlaying('/library', { os: 'web', width: 1440, playback: playingFixture() });

    expect(keydownListenerAdds(addListener)).toHaveLength(0);
  });

  it('registers no keydown listener on a narrow web window either', async () => {
    await openTabsPlaying('/library', { os: 'web', width: 999, playback: playingFixture() });

    expect(keydownListenerAdds(addListener)).toHaveLength(0);
  });
});

describe('tabs layout: renders no player bar of its own even with a queued second track', () => {
  it('renders no player bar on a 1440px web window', async () => {
    testQueue.getState().loadQueue(
      [
        {
          source: { kind: 'library', trackId: asTrackId('trk-1') },
          title: 'A Title',
          artist: 'An Artist',
          artworkUrl: null,
        },
        {
          source: { kind: 'library', trackId: asTrackId('trk-2') },
          title: 'B Title',
          artist: 'B Artist',
          artworkUrl: null,
        },
      ],
      0,
      null,
    );

    await openTabsPlaying('/library', { os: 'web', width: 1440, playback: playingFixture() });

    expect(screen.queryByTestId('player-bar')).toBeNull();

    testQueue.getState().clearQueue();
  });
});

describe('tabs layout: renders no idle player bar of its own', () => {
  it.each(['/discover', '/settings', '/library/playlist/42'])(
    'renders no player bar on %s on a 1440px web window',
    async (url) => {
      await openTabs(url, { os: 'web', width: 1440 });

      expect(screen.queryByTestId('player-bar')).toBeNull();
    },
  );

  it('shows neither player bar nor idle placeholder on a 390px phone', async () => {
    await openTabs('/library', { os: NATIVE_OS, width: 390 });

    expect(screen.queryByTestId('player-bar')).toBeNull();
    expect(screen.queryByText('Pick something to play')).toBeNull();
  });
});
