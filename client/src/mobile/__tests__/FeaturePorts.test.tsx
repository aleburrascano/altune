import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { TestServices } from '@testing/testServices';
import { act, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react-native';
import type { PropsWithChildren } from 'react';

import { useAcquisition } from '@features/acquisition';
import { AddToPlaylistSheet } from '@features/playlists';
import {
  discoveryResultFactory,
  playlistDetailResponseFactory,
  trackResponseFactory,
} from '@testing/factories';
import { TestPlaybackPorts } from '@testing/fakes/player/TestPlaybackPorts';
import { createMemoryAcquisitionPort } from '@testing/fakes/acquisition/inMemoryAcquisitionPort';
import { DetailScreen } from '@features/detail';
import { createMemoryDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { DiscoverScreen, createSearchStateStore } from '@features/discovery';
import { createMemoryDiscoverPort } from '@testing/fakes/discovery/inMemoryDiscoverPort';
import { createMemoryFavoritesPort } from '@testing/fakes/discovery/inMemoryFavoritesPort';
import { LibraryScreen, SidebarPlaylists, usePlaylistActions } from '@features/library';
import { asPlaylistId, asTrackId, type DiscoveryResult } from '@shared/catalog';
import {
  createFocusControl,
  detailHref,
  readDetailHandoff,
  type Navigator,
} from '@shared/navigation';
import { createMemoryPlaylistsPort } from '@testing/fakes/playlists/inMemoryPlaylistsPort';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import { SettingsScreen } from '@features/settings';
import { MemoryThemePreference } from '@testing/fakes/ui/MemoryThemePreference';
import { createMemorySettingsPort } from '@testing/fakes/settings/inMemorySettingsPort';
import { signInTestUser } from '@testing/signInTestUser';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { retryOptionsWithJitter } from '@testing/retryOptions';
import { createPlaybackWrapper, idlePlayback } from '@testing/queryHarness';
import { testQueue } from '@testing/fakes/queue/testQueue';
import { FeaturePorts } from '@/mobile/wiring/FeaturePorts';
import type { FeaturePortSet } from '@/mobile/wiring/httpFeaturePorts';
import { httpFeaturePorts } from '@testing/testApi';

const navigator: Navigator = {
  push: jest.fn(),
  replace: jest.fn(),
  back: jest.fn(),
  canGoBack: () => false,
};

function providing(ports: FeaturePortSet) {
  const searchState = createSearchStateStore(() => () => undefined);
  const queryClient = new QueryClient();
  return function Wrapper({ children }: PropsWithChildren) {
    return (
      <TestServices>
        <QueryClientProvider client={queryClient}>
          <FeaturePorts
            ports={ports}
            searchState={searchState}
            offline={testOffline}
            acquisition={testAcquisition}
            queueStore={testQueue}
          >
            {children}
          </FeaturePorts>
        </QueryClientProvider>
      </TestServices>
    );
  };
}

describe('FeaturePorts', () => {
  it('hands the library retry the acquisition port it was given', async () => {
    await signInTestUser();
    const memoryAcquisition = createMemoryAcquisitionPort({ trackIds: ['t1'] });
    const failed = trackResponseFactory.build({
      id: asTrackId('t1'),
      acquisition_status: 'failed',
    });
    const memory: FeaturePortSet = {
      ...httpFeaturePorts,
      acquisition: memoryAcquisition.port,
      library: createMemoryLibraryPort({ tracks: [failed] }),
    };
    const Ports = providing(memory);
    render(<LibraryScreen navigator={navigator} />, {
      wrapper: ({ children }: PropsWithChildren) => (
        <Ports>
          <TestPlaybackPorts>{children}</TestPlaybackPorts>
        </Ports>
      ),
    });

    fireEvent.press(screen.getByTestId('library-chip-tracks'));
    fireEvent.press(await screen.findByTestId('library-row-retry-t1'));

    await waitFor(() => expect(memoryAcquisition.retried).toEqual(['t1']));
  });

  it('hands the library playlist actions the playlists port it was given', async () => {
    await signInTestUser();
    const memoryPlaylists = createMemoryPlaylistsPort();
    const memory: FeaturePortSet = {
      ...httpFeaturePorts,
      library: createMemoryLibraryPort(),
      playlists: memoryPlaylists,
    };
    const Ports = providing(memory);
    const { result } = renderHook(() => usePlaylistActions(), {
      wrapper: ({ children }: PropsWithChildren) => <Ports>{children}</Ports>,
    });

    act(() => result.current.createPlaylist('Road Trip'));

    await waitFor(async () =>
      expect((await memoryPlaylists.getPlaylists()).items.map((p) => p.name)).toEqual([
        'Road Trip',
      ]),
    );
  });

  it('hands the add-to-playlist sheet the playlists port it was given', async () => {
    await signInTestUser();
    const memoryPlaylists = createMemoryPlaylistsPort();
    const memory: FeaturePortSet = { ...httpFeaturePorts, playlists: memoryPlaylists };
    const Ports = providing(memory);
    render(
      <AddToPlaylistSheet
        visible
        label="1 track"
        resolveTrackIds={() => Promise.resolve([asTrackId('t1')])}
        onClose={jest.fn()}
      />,
      { wrapper: ({ children }: PropsWithChildren) => <Ports>{children}</Ports> },
    );

    fireEvent.press(await screen.findByTestId('add-to-playlist-create-new'));
    fireEvent.changeText(screen.getByTestId('create-playlist-input'), 'Late Night');
    fireEvent.press(screen.getByTestId('create-playlist-confirm'));

    await waitFor(async () =>
      expect((await memoryPlaylists.getPlaylists()).items.map((p) => p.name)).toEqual([
        'Late Night',
      ]),
    );
  });

  it('hands the settings screen the settings port it was given', async () => {
    await signInTestUser();
    const page = { scanned: 9, updated: 2, truncated: false, nextOffset: 0 };
    const memory = { ...httpFeaturePorts, settings: createMemorySettingsPort({ pages: [page] }) };

    const Ports = providing(memory);
    render(<SettingsScreen retryOptions={retryOptionsWithJitter()} />, {
      wrapper: ({ children }: PropsWithChildren) => (
        <TestServices>
          <QueryClientProvider client={new QueryClient()}>
            <MemoryThemePreference>
              <Ports>{children}</Ports>
            </MemoryThemePreference>
          </QueryClientProvider>
        </TestServices>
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
        focus={createFocusControl().source}
        dismissKeyboard={jest.fn()}
      />,
      {
        wrapper: ({ children }: PropsWithChildren) => (
          <TestServices>
            <QueryClientProvider client={new QueryClient()}>
              <Ports>{children}</Ports>
            </QueryClientProvider>
          </TestServices>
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
          focus={createFocusControl().source}
          dismissKeyboard={jest.fn()}
        />,
        {
          wrapper: ({ children }: PropsWithChildren) => (
            <TestServices>
              <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
            </TestServices>
          ),
        },
      ),
    ).toThrow('no discovery deps provided');
  });

  it('hands the library sidebar the library port it was given', async () => {
    const playlist = playlistDetailResponseFactory.build({
      id: asPlaylistId('p1'),
      name: 'Late Night',
      created_at: '2024-01-01T00:00:00Z',
      updated_at: '2024-01-01T00:00:00Z',
    });
    const memory = {
      ...httpFeaturePorts,
      library: createMemoryLibraryPort({ playlists: [playlist] }),
      playlists: createMemoryPlaylistsPort(),
    };

    const Ports = providing(memory);
    render(<SidebarPlaylists navigator={navigator} />, {
      wrapper: ({ children }: PropsWithChildren) => (
        <TestServices>
          <QueryClientProvider client={new QueryClient()}>
            <Ports>{children}</Ports>
          </QueryClientProvider>
        </TestServices>
      ),
    });

    expect(await screen.findByText('Late Night')).toBeTruthy();
  });

  it('hands the detail screen the detail port it was given', async () => {
    const album: DiscoveryResult = discoveryResultFactory.build({
      kind: 'album',
      title: 'Kid A',
      subtitle: 'Radiohead',
      image_url: null,
      confidence: 'high',
      sources: [{ provider: 'deezer', external_id: '9', url: 'https://example.test/9' }],
      extras: {},
    });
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
    const album: DiscoveryResult = discoveryResultFactory.build({
      kind: 'album',
      title: 'Kid A',
      subtitle: 'Radiohead',
      image_url: null,
      confidence: 'high',
      sources: [],
      extras: {},
    });
    const handoff = readDetailHandoff(detailHref('/discover/detail', album).params.handoff);
    if (handoff === null) throw new Error('the handoff just stored was not found');

    expect(() =>
      render(<DetailScreen handoff={handoff} tabRoot="discover" navigator={navigator} />, {
        wrapper: ({ children }: PropsWithChildren) => (
          <TestServices>
            <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
          </TestServices>
        ),
      }),
    ).toThrow('no detail port provided');
  });

  it('throws for the library port when nothing provides it', () => {
    expect(() =>
      render(<SidebarPlaylists navigator={navigator} />, {
        wrapper: ({ children }: PropsWithChildren) => (
          <TestServices>
            <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
          </TestServices>
        ),
      }),
    ).toThrow('no library port provided');
  });

  it('throws for the acquisition when nothing provides it', () => {
    expect(() => renderHook(() => useAcquisition())).toThrow('no acquisition provided');
  });

  it('throws for the settings port when nothing provides it', () => {
    expect(() =>
      render(<SettingsScreen retryOptions={retryOptionsWithJitter()} />, {
        wrapper: ({ children }: PropsWithChildren) => (
          <TestServices>
            <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
          </TestServices>
        ),
      }),
    ).toThrow('no settings port provided');
  });
});
