import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import type { PlaylistsPort } from '@features/playlists';
import { useAppMutation, useOptimisticMutation } from '@shared/query';
import { createMemoryPlaylistsPort } from '@testing/fakes/playlists/inMemoryPlaylistsPort';
import { signInTestUser } from '@testing/signInTestUser';
import { createShowFailure, platformDialogs } from '@shared/ui';
import { testLifecycle, testTelemetry, TestServices } from '@testing/testServices';
import { libraryPlaylists } from '@/mobile/bridges/libraryToPlaylists';

const showFailure = createShowFailure({ telemetry: testTelemetry, dialogs: platformDialogs });

let port: PlaylistsPort;

beforeEach(async () => {
  await signInTestUser();
  port = createMemoryPlaylistsPort();
});

interface WrapperProps {
  children: ReactNode;
}

function wrapper({ children }: WrapperProps) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return (
    <TestServices>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </TestServices>
  );
}

async function playlistNames(): Promise<string[]> {
  const { items } = await port.getPlaylists();
  return items.map((playlist) => playlist.name);
}

describe('the library bridge to playlists', () => {
  it('lets library create a playlist on the playlists port', async () => {
    const slot = libraryPlaylists(port, testLifecycle, showFailure);
    const { result } = renderHook(
      () => useAppMutation(slot.createMutation(slot.createAttemptKeys())),
      { wrapper },
    );

    act(() => {
      result.current.mutate('Focus');
    });

    await waitFor(async () => expect(await playlistNames()).toEqual(['Focus']));
  });

  it('lets library rename a playlist on the playlists port', async () => {
    const created = await port.createPlaylist({ name: 'Focus' }, 'key-1');
    const slot = libraryPlaylists(port, testLifecycle, showFailure);
    const { result } = renderHook(() => useOptimisticMutation(slot.renameMutation(created.id)), {
      wrapper,
    });

    act(() => {
      result.current.mutate('Deep work');
    });

    await waitFor(async () => expect(await playlistNames()).toEqual(['Deep work']));
  });

  it('lets library delete a playlist on the playlists port', async () => {
    const created = await port.createPlaylist({ name: 'Focus' }, 'key-1');
    const slot = libraryPlaylists(port, testLifecycle, showFailure);
    const { result } = renderHook(() => useAppMutation(slot.deleteMutation(created.id)), {
      wrapper,
    });

    act(() => {
      result.current.mutate();
    });

    await waitFor(async () => expect(await playlistNames()).toEqual([]));
  });
});
