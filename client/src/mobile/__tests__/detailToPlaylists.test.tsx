import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { TestServices } from '@testing/testServices';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';

import { asTrackId } from '@shared/catalog';
import { PlaylistsProvider } from '@features/playlists';
import { createMemoryPlaylistsPort } from '@testing/fakes/playlists/inMemoryPlaylistsPort';
import { signInTestUser } from '@testing/signInTestUser';
import { detailPlaylistSheet as PlaylistSheet } from '@/mobile/bridges/detailToPlaylists';

beforeEach(async () => {
  await signInTestUser();
});

describe('the detail bridge to playlists', () => {
  it('shows detail the playlists the playlists port holds, and closes on request', async () => {
    const port = createMemoryPlaylistsPort();
    await port.createPlaylist({ name: 'Focus' }, 'key-1');
    const onClose = jest.fn();
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });

    render(
      <TestServices>
        <QueryClientProvider client={queryClient}>
          <PlaylistsProvider port={port}>
            <PlaylistSheet
              visible
              label="Track One"
              resolveTrackIds={() => Promise.resolve([asTrackId('t1')])}
              onClose={onClose}
            />
          </PlaylistsProvider>
        </QueryClientProvider>
      </TestServices>,
    );

    await waitFor(() => expect(screen.getByText('Focus')).toBeTruthy());
    act(() => {
      fireEvent.press(screen.getByText('Focus'));
    });
    await waitFor(() => expect(onClose).toHaveBeenCalled());
  });
});
