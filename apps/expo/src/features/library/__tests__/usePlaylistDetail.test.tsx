import { TestPlaybackPorts } from '@testing/fakes/playback/PlaybackPorts';
import { testLibraryAcquisition } from '@testing/fakes/download/testAcquisition';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react-native';
import type { ReactNode } from 'react';
import { asPlaylistId, type PlaylistDetailResponse } from '@shared/catalog';
import { playlistDetailResponseFactory } from '@testing/factories';
import { playlistKeys } from '@shared/query';
import { LibraryProvider } from '@features/library/view/library/Provider';
import { usePlaylistDetail } from '@features/library/view/playlist/detail/useScreenQuery';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import type { LibraryPort } from '@features/library/ports/ports';
import { libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';
import { libraryPinned } from '@testing/fakes/offline/testOffline';
const detail: PlaylistDetailResponse = playlistDetailResponseFactory.build({
  id: asPlaylistId('p1'),
  name: 'Mix',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
});

let client: QueryClient;
interface PlaylistSpy {
  getPlaylist: jest.Mock;
}

interface WrapperProps {
  readonly children: ReactNode;
}

let port: LibraryPort & PlaylistSpy;

function wrapper({ children }: WrapperProps) {
  return (
    <QueryClientProvider client={client}>
      <TestPlaybackPorts>
        <LibraryProvider
          acquisition={testLibraryAcquisition}
          playlists={libraryPlaylists()}
          offline={libraryPinned}
          port={port}
        >
          {children}
        </LibraryProvider>
      </TestPlaybackPorts>
    </QueryClientProvider>
  );
}

beforeEach(() => {
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const memory = createMemoryLibraryPort({ playlists: [detail] });
  port = { ...memory, getPlaylist: jest.fn(memory.getPlaylist) };
});

afterEach(() => client.clear());

describe('usePlaylistDetail', () => {
  it('fetches the playlist and caches it under the detail key', async () => {
    const id = asPlaylistId('p1');

    const { result } = renderHook(() => usePlaylistDetail(id), { wrapper });

    await waitFor(() => expect(result.current.data).toEqual(detail));
    expect(port.getPlaylist).toHaveBeenCalledWith('p1', expect.any(AbortSignal));
    expect(client.getQueryData(playlistKeys.detail(id))).toEqual(detail);
  });

  it('surfaces fetch errors', async () => {
    port.getPlaylist.mockRejectedValue(new Error('boom'));

    const { result } = renderHook(() => usePlaylistDetail(asPlaylistId('p1')), { wrapper });

    await waitFor(() => expect(result.current.error).toEqual(new Error('boom')));
  });

  it('never goes stale on its own', async () => {
    const { result } = renderHook(() => usePlaylistDetail(asPlaylistId('p1')), { wrapper });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.isStale).toBe(false);
  });
});
