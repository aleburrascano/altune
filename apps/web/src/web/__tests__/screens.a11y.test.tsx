import { render, screen } from '@testing-library/react';
import axe from 'axe-core';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { AuthProvider } from '@shared/auth';
import type { AuthSession, LinkReply } from '@shared/auth';
import type { FakeAuthSourceScript } from '@testing/fakeAuthSource';
import {
  DevicePrefsProvider,
  createDevicePrefs,
  createLocalPrefsStorage,
  createThemeRoot,
} from '@shared/devicePrefs';
import { DownloadsProvider } from '@features/download';
import type { DownloadsService } from '@features/download';
import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import { PlayerProvider } from '@features/playback';
import { SearchProvider } from '@features/search';
import { SettingsProvider } from '@features/settings';
import type { SettingsPorts } from '@features/settings';
import { AppRoutes } from '@/web/view/AppRoutes';
import { axeFindings, describeFindings } from '@testing/axe';
import { tokenBodyFactory, userBodyFactory } from '@testing/factories';
import { deferred, fakeAuthSource, signedOutRead } from '@testing/fakeAuthSource';
import { IDLE_SNAPSHOT, fakePlayer } from '@testing/fakePlayer';
import {
  albumOf,
  artistOf,
  fakeLibraryPorts,
  playlistDetailOf,
  playlistOf,
  trackOf,
  trackPageOf,
} from '@testing/libraryFakes';
import { MapStorage } from '@testing/mapStorage';
import { fakeSearchPorts, hitListOf, hitOf, pageOf } from '@testing/searchFakes';

const ONE_HOUR_S = 3600;
const FAR_FUTURE_EXPIRY_S = 4_102_444_800;
const THEMES = ['light', 'dark'] as const;

const SESSION: AuthSession = tokenBodyFactory.build({
  access_token: 'access-1',
  expires_in: ONE_HOUR_S,
  expires_at: FAR_FUTURE_EXPIRY_S,
  user: userBodyFactory.build({ id: 'user-1', email: 'ada@example.com' }),
});

const TRACK_HIT = hitOf({ title: 'First Light', subtitle: 'Ada Artist', album: 'Dawn' });
const ALBUM_HIT = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  identityKey: 'album-key-1',
  sources: [{ provider: 'deezer', externalId: '200' }],
  trackCount: 3,
  year: 1999,
});
const ARTIST_HIT = hitOf({
  kind: 'artist',
  title: 'Ada Artist',
  subtitle: null,
  identityKey: 'artist-key-1',
  sources: [{ provider: 'deezer', externalId: '300' }],
});

const FIXTURE_TRACKS = [
  trackOf(),
  trackOf({ id: 'track-2', title: 'Second Wind', status: 'pending' }),
  trackOf({ id: 'track-3', title: 'Third Rail', status: 'failed' }),
];

function searchPorts() {
  const base = fakeSearchPorts();
  return {
    ...base,
    search: {
      ...base.search,
      search: () =>
        Promise.resolve(pageOf({ results: [TRACK_HIT, ALBUM_HIT, ARTIST_HIT], total: 3 })),
    },
    detail: {
      ...base.detail,
      albumTracks: () => Promise.resolve(hitListOf([TRACK_HIT])),
      artistContent: () =>
        Promise.resolve({ topTracks: hitListOf([TRACK_HIT]), albums: hitListOf([ALBUM_HIT]) }),
    },
  };
}

function libraryPorts() {
  const base = fakeLibraryPorts();
  return {
    ...base,
    library: {
      ...base.library,
      tracks: () => Promise.resolve(trackPageOf(FIXTURE_TRACKS)),
      albums: () => Promise.resolve({ items: [albumOf()], total: 1 }),
      artists: () => Promise.resolve({ items: [artistOf()], total: 1 }),
    },
    playlists: {
      ...base.playlists,
      list: () => Promise.resolve({ items: [playlistOf()], total: 1 }),
      detail: () => Promise.resolve(playlistDetailOf({ tracks: FIXTURE_TRACKS })),
    },
  };
}

function busyDownloads(): DownloadsService {
  const state = {
    lifecycle: {
      entries: {
        'track-2': {
          trackId: 'track-2',
          phase: 'downloading',
          title: 'Second Wind',
          artist: 'Ada Artist',
        },
        'track-3': {
          trackId: 'track-3',
          phase: 'failed',
          title: 'Third Rail',
          artist: 'Ada Artist',
        },
      },
      statuses: {},
    },
    stream: 'live',
  } as const;
  return {
    getState: () => state,
    subscribe: () => () => undefined,
    connect: () => () => undefined,
    retry: () => Promise.resolve({ kind: 'started' }),
  };
}

function settingsPorts(): SettingsPorts {
  return {
    settings: {
      backfillFeatured: () =>
        Promise.resolve({ scanned: 0, updated: 0, truncated: false, nextOffset: 0 }),
      clearSearchHistory: () => Promise.resolve(),
    },
    libraryChanged: () => undefined,
    historyCleared: () => undefined,
  };
}

function entryOf(path: string) {
  const [pathname = '/', query] = path.split('?');
  return {
    pathname,
    search: query === undefined ? '' : `?${query}`,
    state: { recovery: true },
  };
}

function linkScript(screenCase: Screen): FakeAuthSourceScript {
  const failed: LinkReply = { ok: false, reason: 'unknown' };
  const link =
    screenCase.role === 'status' ? deferred<LinkReply>().promise : Promise.resolve(failed);
  return { exchange: () => link, verify: () => link };
}

function renderApp(screenCase: Screen, theme: (typeof THEMES)[number]): void {
  const { path, signedIn } = screenCase;
  const fake = fakeAuthSource({
    session: signedIn ? Promise.resolve({ session: SESSION, error: null }) : signedOutRead(),
    ...linkScript(screenCase),
  });
  const prefs = createDevicePrefs({
    storage: createLocalPrefsStorage(() => new MapStorage()),
    theme: createThemeRoot(document.documentElement),
  });
  prefs.setTheme(theme);
  const player = fakePlayer({
    ...IDLE_SNAPSHOT,
    phase: 'paused',
    durationMs: 215_000,
    current: {
      key: 'track-1',
      trackId: 'track-1',
      title: 'First Light',
      artist: 'Ada Artist',
      artworkUrl: null,
      durationSeconds: 215,
      previewUrl: null,
    },
  });
  render(
    <AuthProvider source={fake.source}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <DevicePrefsProvider store={prefs}>
          <DownloadsProvider service={busyDownloads()}>
            <SettingsProvider ports={settingsPorts()}>
              <PlayerProvider player={player}>
                <LibraryProvider ports={libraryPorts()}>
                  <SearchProvider ports={searchPorts()} playlistSheet={AddToPlaylistSheet}>
                    <MemoryRouter initialEntries={[entryOf(path)]}>
                      <AppRoutes />
                    </MemoryRouter>
                  </SearchProvider>
                </LibraryProvider>
              </PlayerProvider>
            </SettingsProvider>
          </DownloadsProvider>
        </DevicePrefsProvider>
      </QueryClientProvider>
    </AuthProvider>,
  );
}

interface Screen {
  readonly name: string;
  readonly path: string;
  readonly signedIn: boolean;
  readonly ready: string;
  readonly role?: 'status';
}

const LINK_FAILED = "This link didn't work";

const SCREENS: readonly Screen[] = [
  { name: 'sign in', path: '/sign-in', signedIn: false, ready: 'Sign in' },
  { name: 'sign up', path: '/sign-up', signedIn: false, ready: 'Create your account' },
  {
    name: 'forgot password',
    path: '/forgot-password',
    signedIn: false,
    ready: 'Reset your password',
  },
  {
    name: 'reset password',
    path: '/reset-password',
    signedIn: true,
    ready: 'Choose a new password',
  },
  { name: 'home', path: '/', signedIn: true, ready: 'Home' },
  { name: 'search', path: '/search?q=first%20light', signedIn: true, ready: 'Search' },
  {
    name: 'track',
    path: '/track/deezer/100?q=first%20light',
    signedIn: true,
    ready: 'First Light',
  },
  { name: 'album', path: '/album/deezer/200?q=dawn', signedIn: true, ready: 'Dawn' },
  { name: 'artist', path: '/artist/deezer/300?q=ada', signedIn: true, ready: 'Ada Artist' },
  { name: 'library', path: '/library', signedIn: true, ready: 'Library' },
  {
    name: 'library album',
    path: '/library/albums/album-identity-1?title=Dawn',
    signedIn: true,
    ready: 'Dawn',
  },
  {
    name: 'library artist',
    path: '/library/artists/artist-identity-1?title=Ada%20Artist',
    signedIn: true,
    ready: 'Ada Artist',
  },
  { name: 'playlist', path: '/library/playlists/playlist-1', signedIn: true, ready: 'Morning' },
  { name: 'settings', path: '/settings', signedIn: true, ready: 'Settings' },
  { name: 'not found', path: '/nowhere', signedIn: true, ready: 'Page not found' },
  { name: 'oauth link failed', path: '/auth/callback', signedIn: false, ready: LINK_FAILED },
  { name: 'confirm link failed', path: '/auth/confirm', signedIn: false, ready: LINK_FAILED },
  { name: 'recovery link failed', path: '/auth/recovery', signedIn: false, ready: LINK_FAILED },
  {
    name: 'oauth link pending',
    path: '/auth/callback?code=fixture-code',
    signedIn: false,
    ready: 'Signing you in…',
    role: 'status',
  },
  {
    name: 'confirm link pending',
    path: '/auth/confirm?code=fixture-code',
    signedIn: false,
    ready: 'Confirming your email…',
    role: 'status',
  },
  {
    name: 'recovery link pending',
    path: '/auth/recovery?code=fixture-code',
    signedIn: false,
    ready: 'Checking your reset link…',
    role: 'status',
  },
];

describe('every screen has no axe violations (WCAG 2.2 AA tags)', () => {
  for (const theme of THEMES) {
    it.each(SCREENS)(`$name in the ${theme} theme`, async (screenCase) => {
      renderApp(screenCase, theme);
      if (screenCase.role === 'status') {
        expect(await screen.findByText(screenCase.ready)).toHaveAttribute('role', 'status');
      } else await screen.findByRole('heading', { name: screenCase.ready });

      const findings = await axeFindings(axe, document.body);

      expect(describeFindings(findings)).toEqual([]);
    });
  }
});
