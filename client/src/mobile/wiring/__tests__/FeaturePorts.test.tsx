import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react-native';
import type { PropsWithChildren } from 'react';

import { useAcquisitionPort } from '@shared/acquisition';
import { createMemoryAcquisitionPort } from '@testing/fakes/acquisition/inMemoryAcquisitionPort';
import { useCreatePlaylist, useRenamePlaylist } from '@features/playlists';
import { createMemoryPlaylistsPort } from '@testing/fakes/playlists/inMemoryPlaylistsPort';
import { DetailScreen } from '@features/detail';
import { createMemoryDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { DiscoverScreen, createSearchStateStore } from '@features/discovery';
import { createMemoryDiscoverPort } from '@testing/fakes/discovery/inMemoryDiscoverPort';
import { createMemoryFavoritesPort } from '@testing/fakes/discovery/inMemoryFavoritesPort';
import { SidebarPlaylists } from '@features/library';
import { asPlaylistId, type DiscoveryResult } from '@shared/catalog';
import { detailHref, readDetailHandoff, type Navigator } from '@shared/navigation';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import { SettingsScreen } from '@features/settings';
import { createMemorySettingsPort } from '@testing/fakes/settings/inMemorySettingsPort';
import { signInTestUser } from '@testing/signInTestUser';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { retryOptionsWithJitter } from '@testing/retryOptions';
import { createPlaybackWrapper, idlePlayback } from '@testing/queryHarness';
import { FeaturePorts, httpFeaturePorts, type FeaturePortSet } from '@/mobile';

type HookPorts = Omit<
  FeaturePortSet,
  'settings' | 'library' | 'detail' | 'discover' | 'favorites' | 'searchHistory' | 'playlists'
>;

const navigator: Navigator = {
  push: jest.fn(),
  replace: jest.fn(),
  back: jest.fn(),
  canGoBack: () => false,
};

function useEveryPort(): HookPorts {
  return {
    acquisition: useAcquisitionPort(),
  };
}

function providing(ports: FeaturePortSet) {
  const searchState = createSearchStateStore(() => () => undefined);
  return function Wrapper({ children }: PropsWithChildren) {
    return (
      <FeaturePorts ports={ports} searchState={searchState} offline={testOffline}>
        {children}
      </FeaturePorts>
    );
  };
}

function withoutScreenPorts({
  settings: _settings,
  library: _library,
  detail: _detail,
  discover: _discover,
  favorites: _favorites,
  searchHistory: _searchHistory,
  playlists: _playlists,
  ...hookPorts
}: FeaturePortSet): HookPorts {
  return hookPorts;
}

describe('FeaturePorts', () => {
  it('hands every feature hook its HTTP adapter from the production port set', () => {
    const { result } = renderHook(useEveryPort, { wrapper: providing(httpFeaturePorts) });

    expect(result.current).toEqual(withoutScreenPorts(httpFeaturePorts));
    for (const key of Object.keys(result.current) as (keyof HookPorts)[]) {
      expect(result.current[key]).toBe(httpFeaturePorts[key]);
    }
  });

  it('hands every feature hook the in-memory port it was given', () => {
    const memory: FeaturePortSet = {
      acquisition: createMemoryAcquisitionPort({ trackIds: [] }).port,
      detail: createMemoryDetailPort(),
      discover: createMemoryDiscoverPort(),
      favorites: createMemoryFavoritesPort(),
      library: createMemoryLibraryPort(),
      playlists: createMemoryPlaylistsPort(),
      searchHistory: httpFeaturePorts.searchHistory,
      settings: createMemorySettingsPort(),
    };

    const { result } = renderHook(useEveryPort, { wrapper: providing(memory) });

    for (const key of Object.keys(result.current) as (keyof HookPorts)[]) {
      expect(result.current[key]).toBe(memory[key]);
    }
  });

  it('hands the settings screen the settings port it was given', async () => {
    await signInTestUser();
    const page = { scanned: 9, updated: 2, truncated: false, nextOffset: 0 };
    const memory = { ...httpFeaturePorts, settings: createMemorySettingsPort({ pages: [page] }) };

    const Ports = providing(memory);
    render(<SettingsScreen retryOptions={retryOptionsWithJitter()} />, {
      wrapper: ({ children }: PropsWithChildren) => (
        <QueryClientProvider client={new QueryClient()}>
          <Ports>{children}</Ports>
        </QueryClientProvider>
      ),
    });
    fireEvent.press(screen.getByTestId('settings-backfill-featured'));

    expect(await screen.findByText('Updated 2 of 9 tracks')).toBeTruthy();
  });

  it('hands the discover screen the discover port it was given', async () => {
    await signInTestUser();
    const memory = {
      ...httpFeaturePorts,
      discover: createMemoryDiscoverPort({ history: ['kid a'] }),
      favorites: createMemoryFavoritesPort(),
    };

    const Ports = providing(memory);
    render(
      <DiscoverScreen
        navigator={navigator}
        useFocus={() => undefined}
        dismissKeyboard={jest.fn()}
      />,
      {
        wrapper: ({ children }: PropsWithChildren) => (
          <QueryClientProvider client={new QueryClient()}>
            <Ports>{children}</Ports>
          </QueryClientProvider>
        ),
      },
    );

    expect(await screen.findByTestId('discover-history-row-0')).toBeTruthy();
  });

  it.each(['discover', 'favorites'])('throws for the %s port when nothing provides it', (_name) => {
    expect(() =>
      render(
        <DiscoverScreen
          navigator={navigator}
          useFocus={() => undefined}
          dismissKeyboard={jest.fn()}
        />,
        {
          wrapper: ({ children }: PropsWithChildren) => (
            <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
          ),
        },
      ),
    ).toThrow('no discovery deps provided');
  });

  it('hands the library sidebar the library port it was given', async () => {
    const playlist = {
      id: asPlaylistId('p1'),
      name: 'Late Night',
      track_count: 0,
      preview_artwork_urls: [],
      created_at: '2024-01-01T00:00:00Z',
      updated_at: '2024-01-01T00:00:00Z',
      total_duration_seconds: 0,
      tracks: [],
    };
    const memory = {
      ...httpFeaturePorts,
      library: createMemoryLibraryPort({ playlists: [playlist] }),
      playlists: createMemoryPlaylistsPort(),
    };

    const Ports = providing(memory);
    render(<SidebarPlaylists navigator={navigator} />, {
      wrapper: ({ children }: PropsWithChildren) => (
        <QueryClientProvider client={new QueryClient()}>
          <Ports>{children}</Ports>
        </QueryClientProvider>
      ),
    });

    expect(await screen.findByText('Late Night')).toBeTruthy();
  });

  it('hands the detail screen the detail port it was given', async () => {
    const album: DiscoveryResult = {
      kind: 'album',
      title: 'Kid A',
      subtitle: 'Radiohead',
      image_url: null,
      confidence: 'high',
      sources: [{ provider: 'deezer', external_id: '9', url: 'https://example.test/9' }],
      extras: {},
    };
    const tracks = {
      items: [{ ...album, kind: 'track' as const, title: 'Everything In Its Right Place' }],
      provider_name: 'memory',
      status: 'ok' as const,
    };
    const memory = {
      ...httpFeaturePorts,
      detail: createMemoryDetailPort({ albumTracks: { 'Kid A': tracks } }),
    };
    const handoff = readDetailHandoff(detailHref('/discover/detail', album).params.handoff);
    if (handoff === null) throw new Error('the handoff just stored was not found');

    render(<DetailScreen handoff={handoff} tabRoot="discover" navigator={navigator} />, {
      wrapper: createPlaybackWrapper(new QueryClient(), idlePlayback, memory),
    });

    expect(await screen.findByText('Everything In Its Right Place')).toBeTruthy();
  });

  it('throws for the detail port when nothing provides it', () => {
    const album: DiscoveryResult = {
      kind: 'album',
      title: 'Kid A',
      subtitle: 'Radiohead',
      image_url: null,
      confidence: 'high',
      sources: [],
      extras: {},
    };
    const handoff = readDetailHandoff(detailHref('/discover/detail', album).params.handoff);
    if (handoff === null) throw new Error('the handoff just stored was not found');

    expect(() =>
      render(<DetailScreen handoff={handoff} tabRoot="discover" navigator={navigator} />, {
        wrapper: ({ children }: PropsWithChildren) => (
          <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
        ),
      }),
    ).toThrow('no detail port provided');
  });

  it('throws for the library port when nothing provides it', () => {
    expect(() =>
      render(<SidebarPlaylists navigator={navigator} />, {
        wrapper: ({ children }: PropsWithChildren) => (
          <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
        ),
      }),
    ).toThrow('no library port provided');
  });

  it('throws for the acquisition port when nothing provides it', () => {
    expect(() => renderHook(() => useAcquisitionPort())).toThrow('no acquisition port provided');
  });

  it('throws for the playlists port when nothing provides it', () => {
    expect(() => renderHook(() => useRenamePlaylist(asPlaylistId('p1')))).toThrow(
      'no playlists port provided',
    );
  });

  it('hands the playlist hooks the playlists port it was given', async () => {
    await signInTestUser();
    const playlists = createMemoryPlaylistsPort();
    const Ports = providing({ ...httpFeaturePorts, playlists });

    const { result } = renderHook(() => useCreatePlaylist(), {
      wrapper: ({ children }: PropsWithChildren) => (
        <QueryClientProvider client={new QueryClient()}>
          <Ports>{children}</Ports>
        </QueryClientProvider>
      ),
    });
    act(() => result.current.mutate('Road Trip'));

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect((await playlists.getPlaylists()).items.map((p) => p.name)).toEqual(['Road Trip']);
  });

  it('throws for the settings port when nothing provides it', () => {
    expect(() =>
      render(<SettingsScreen retryOptions={retryOptionsWithJitter()} />, {
        wrapper: ({ children }: PropsWithChildren) => (
          <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
        ),
      }),
    ).toThrow('no settings port provided');
  });
});
