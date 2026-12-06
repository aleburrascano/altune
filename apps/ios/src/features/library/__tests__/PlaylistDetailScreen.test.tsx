import type { ReactNode } from 'react';
import { TestServices } from '@testing/testServices';
import { setPlatformOS } from '@testing/setPlatformOS';
import { setWindowWidth } from '@testing/setWindowWidth';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, waitFor } from '@testing-library/react-native';
import { asPlaylistId, asTrackId } from '@shared/catalog';
import type { Navigator } from '@shared/navigation';
import { playlistDetailResponseFactory, trackResponseFactory } from '@testing/factories';
import { signInTestUser } from '@testing/signInTestUser';
import { PlaylistDetailScreen } from '@features/library/view/PlaylistDetailScreen';
import { warmUpFirstRender } from '@testing/warmUpFirstRender';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { HttpLibraryPorts } from '@features/library/__tests__/HttpLibraryPorts';
import { acceptTelemetry, shownFailureSurfaces } from '@features/library/__tests__/failureShown';

const { pinnedStore } = testOffline;
const { __http } = require('@testing/doubles/fetch.js');

const PLAYLIST_ID = asPlaylistId('p1');

const navigator: Navigator = {
  push: jest.fn(),
  replace: jest.fn(),
  back: jest.fn(),
  canGoBack: () => false,
};

interface WrapperProps {
  children: ReactNode;
}

const TEST_TIMEOUT_MS = 60_000;

function wrapper({ children }: WrapperProps) {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: Infinity },
      mutations: { gcTime: Infinity },
    },
  });
  return (
    <TestServices>
      <QueryClientProvider client={client}>
        <HttpLibraryPorts>{children}</HttpLibraryPorts>
      </QueryClientProvider>
    </TestServices>
  );
}

warmUpFirstRender(async () => {
  await signInTestUser();

  __http.reply('GET /v1/playlists/p1', { status: 500, json: { message: 'warm-up failure' } });
  const failed = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
    wrapper,
  });
  await failed.findByTestId('playlist-detail-retry');
  failed.unmount();
  __http.reset();

  __http.reply('GET /v1/playlists/p1', { status: 200, json: playlistBody });
  const loaded = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
    wrapper,
  });
  await loaded.findByText('Road Trip');
  loaded.unmount();
});

const SERVER_MESSAGE = 'playlist shard 7 is down for daft punk homework';
const LOG_LINE = '[library] playlist detail query failed';

const playlistBody = playlistDetailResponseFactory.build({
  id: asPlaylistId('p1'),
  name: 'Road Trip',
  created_at: '2024-01-01T00:00:00Z',
  updated_at: '2024-01-01T00:00:00Z',
});

let logs: RecordedLogs;

function detailFailureLogs(): unknown[][] {
  return logs.warnings.filter(([message]) => message === LOG_LINE);
}

const WIDE_WIDTH = 1440;
const PHONE_WIDTH = 390;
const WIDE_EDGE_WIDTH = 1000;
const NARROW_EDGE_WIDTH = 999;

describe('PlaylistDetailScreen — a failed load', () => {
  beforeEach(async () => {
    logs = recordLogs();
    await signInTestUser();
  });

  it('offers a retry instead of claiming the playlist is gone when the API fails', async () => {
    __http.reply('GET /v1/playlists/p1', { status: 500, json: { message: SERVER_MESSAGE } });

    const screen = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
      wrapper,
    });

    expect(await screen.findByTestId('playlist-detail-retry')).toBeTruthy();
    expect(screen.queryByText('Playlist not found')).toBeNull();
    expect(screen.getByText('Something went wrong on our end. Please try again.')).toBeTruthy();
  });

  it('offers a retry and the offline copy when the device cannot reach the API', async () => {
    __http.fail('GET /v1/playlists/p1');

    const screen = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
      wrapper,
    });

    expect(await screen.findByTestId('playlist-detail-retry')).toBeTruthy();
    expect(screen.queryByText('Playlist not found')).toBeNull();
    expect(screen.getByText('No connection')).toBeTruthy();
    expect(detailFailureLogs()).toEqual([
      [LOG_LINE, expect.objectContaining({ playlistId: 'p1', failure: 'network' })],
    ]);
  });

  it('logs the playlist, the status and the failure class without the server message', async () => {
    __http.reply('GET /v1/playlists/p1', {
      status: 500,
      json: { message: SERVER_MESSAGE, code: 'catalog.temporarily_unavailable' },
    });

    const screen = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
      wrapper,
    });

    await screen.findByTestId('playlist-detail-retry');
    expect(detailFailureLogs()).toEqual([
      [
        LOG_LINE,
        expect.objectContaining({
          playlistId: 'p1',
          status: 500,
          code: 'library.temporarily_unavailable',
          failure: 'server',
        }),
      ],
    ]);
    expect(logs.text()).not.toContain(SERVER_MESSAGE);
  });

  it('shows the playlist once the retry succeeds', async () => {
    __http.replyOnce('GET /v1/playlists/p1', { status: 500, json: { message: SERVER_MESSAGE } });
    __http.reply('GET /v1/playlists/p1', { status: 200, json: playlistBody });

    const screen = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
      wrapper,
    });

    fireEvent.press(await screen.findByTestId('playlist-detail-retry'));

    expect(await screen.findByText('Road Trip')).toBeTruthy();
    expect(screen.queryByTestId('playlist-detail-retry')).toBeNull();
  });

  it('keeps the "Playlist not found" copy and no retry for a playlist that is really gone', async () => {
    __http.reply('GET /v1/playlists/p1', { status: 404, json: { message: 'not found' } });

    const screen = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
      wrapper,
    });

    expect(await screen.findByText('Playlist not found')).toBeTruthy();
    expect(screen.getByText('Go back')).toBeTruthy();
    expect(screen.queryByTestId('playlist-detail-retry')).toBeNull();
    await waitFor(() =>
      expect(detailFailureLogs()).toEqual([
        [
          LOG_LINE,
          expect.objectContaining({ playlistId: 'p1', status: 404, failure: 'not-found' }),
        ],
      ]),
    );
  });
});

const oneReadyTrackPlaylist = {
  ...playlistBody,
  track_count: 1,
  total_duration_seconds: 212,
  tracks: [
    trackResponseFactory.build({
      id: asTrackId('t1'),
      title: 'Aerodynamic',
      artist: 'Daft Punk',
      album: 'Discovery',
      duration_seconds: 212,
      added_at: '2026-01-01T00:00:00Z',
      artwork_url: null,
      year: 2001,
      genre: null,
      track_number: null,
      album_artist: null,
      isrc: null,
      audio_ref: 'ref-1',
      acquisition_status: 'ready',
      failure_reason: null,
    }),
  ],
};

describe('PlaylistDetailScreen — offline download controls on native', () => {
  beforeEach(async () => {
    await signInTestUser();
    __http.reply('GET /v1/playlists/p1', { status: 200, json: oneReadyTrackPlaylist });
  });

  async function renderLoaded() {
    const screen = render(<PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />, {
      wrapper,
    });
    await screen.findByText('Road Trip');
    return screen;
  }

  it(
    'still offers Download all in the playlist options on native',
    async () => {
      const screen = await renderLoaded();
      fireEvent.press(screen.getByLabelText('Playlist options'));
      expect(screen.getByLabelText('Download all (1)')).toBeTruthy();
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'still offers Download in the selection bar on native',
    async () => {
      const screen = await renderLoaded();
      fireEvent(screen.getByTestId('library-row-t1'), 'longPress');
      expect(screen.getByText('Download')).toBeTruthy();
    },
    TEST_TIMEOUT_MS,
  );

  describe('when a selected download fails', () => {
    const realPinMany = pinnedStore.getState().pinMany;

    afterEach(() => {
      pinnedStore.setState({ pinMany: realPinMany });
    });

    it(
      'shows the app failure alert for the batch',
      async () => {
        acceptTelemetry();
        pinnedStore.setState({
          pinMany: jest.fn().mockResolvedValue({ requested: 1, failed: 1, refused: null }),
        });
        const screen = await renderLoaded();

        fireEvent(screen.getByTestId('library-row-t1'), 'longPress');
        fireEvent.press(screen.getByText('Download'));

        await waitFor(() => expect(shownFailureSurfaces()).toEqual(['library.pin_batch']));
      },
      TEST_TIMEOUT_MS,
    );
  });
});

const { Platform: RNPlatform } = require('react-native');

describe('PlaylistDetailScreen — wide web layout', () => {
  const originalOS = RNPlatform.OS;

  beforeEach(async () => {
    await signInTestUser();
    __http.reply('GET /v1/playlists/p1', { status: 200, json: oneReadyTrackPlaylist });
    setPlatformOS('web');
    setWindowWidth(WIDE_WIDTH);
  });

  afterEach(() => {
    setPlatformOS(originalOS);
    setWindowWidth(PHONE_WIDTH);
  });

  it(
    'puts the hero to the left and the tracks to the right at 1440px',
    async () => {
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      expect(screen.getByTestId('playlist-wide-hero')).toBeTruthy();
      expect(screen.getByTestId('playlist-wide-tracks')).toBeTruthy();
      const layout = screen.getByTestId('playlist-wide-layout');
      expect(layout.props.style).toEqual(expect.objectContaining({ flexDirection: 'row' }));
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'keeps the single-column layout at a compact width even on web',
    async () => {
      setWindowWidth(PHONE_WIDTH);
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      expect(screen.queryByTestId('playlist-wide-layout')).toBeNull();
    },
    TEST_TIMEOUT_MS,
  );
});

describe('PlaylistDetailScreen — wide web layout edges (#2842)', () => {
  const originalOS = RNPlatform.OS;

  beforeEach(async () => {
    await signInTestUser();
    setPlatformOS('web');
    setWindowWidth(WIDE_WIDTH);
  });

  afterEach(() => {
    setPlatformOS(originalOS);
    setWindowWidth(PHONE_WIDTH);
  });

  function serveOneTrackPlaylist() {
    __http.reply('GET /v1/playlists/p1', { status: 200, json: oneReadyTrackPlaylist });
  }

  it(
    'keeps the hero-left layout for an empty playlist at 1440px',
    async () => {
      __http.reply('GET /v1/playlists/p1', { status: 200, json: playlistBody });
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      expect(screen.queryByTestId('library-row-t1')).toBeNull();
      expect(screen.getByTestId('playlist-wide-hero')).toBeTruthy();
      expect(screen.getByTestId('playlist-wide-layout').props.style).toEqual(
        expect.objectContaining({ flexDirection: 'row' }),
      );
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'lays the hero beside the tracks from exactly 1000px on web',
    async () => {
      serveOneTrackPlaylist();
      setWindowWidth(WIDE_EDGE_WIDTH);
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      expect(screen.getByTestId('playlist-wide-layout')).toBeTruthy();
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'keeps the single-column layout at 999px on web',
    async () => {
      serveOneTrackPlaylist();
      setWindowWidth(NARROW_EDGE_WIDTH);
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      expect(screen.queryByTestId('playlist-wide-layout')).toBeNull();
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'keeps the single-column layout on native at 1440pt',
    async () => {
      serveOneTrackPlaylist();
      setPlatformOS('ios');
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      expect(screen.queryByTestId('playlist-wide-layout')).toBeNull();
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'keeps the single-column layout on native at 999pt',
    async () => {
      serveOneTrackPlaylist();
      setPlatformOS('android');
      setWindowWidth(NARROW_EDGE_WIDTH);
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      expect(screen.queryByTestId('playlist-wide-layout')).toBeNull();
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'enters selection mode from a long press on a track in the wide layout',
    async () => {
      serveOneTrackPlaylist();
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      fireEvent(screen.getByTestId('library-row-t1'), 'longPress');

      expect(screen.getByText('Add to Queue')).toBeTruthy();
    },
    TEST_TIMEOUT_MS,
  );

  it(
    'keeps the playlist options menu in the wide layout',
    async () => {
      serveOneTrackPlaylist();
      const screen = render(
        <PlaylistDetailScreen playlistId={PLAYLIST_ID} navigator={navigator} />,
        {
          wrapper,
        },
      );
      await screen.findByText('Road Trip');

      fireEvent.press(screen.getByLabelText('Playlist options'));

      expect(screen.getByLabelText('Delete Playlist')).toBeTruthy();
    },
    TEST_TIMEOUT_MS,
  );
});
