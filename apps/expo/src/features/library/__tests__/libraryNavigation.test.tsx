import { renderHook } from '@testing-library/react-native';
import { asPlaylistId } from '@shared/catalog';
import type { PlaylistResponse } from '@shared/catalog';
import { createMemoryNavigator } from '@testing/fakes/navigation/inMemoryNavigator';
import { libraryNavigation } from '@features/library/view/library/navigation';
import { playlistResponseFactory } from '@testing/factories';
import { testDetailHandoffs } from '@testing/test/services';

function playlist(id: string): PlaylistResponse {
  return playlistResponseFactory.build({
    id: asPlaylistId(id),
    name: 'A Playlist',
    track_count: 0,
    preview_artwork_urls: [],
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  });
}

describe('libraryNavigation — navigateToPlaylist', () => {
  it('pushes /library/playlist/<id>', () => {
    const router = createMemoryNavigator();
    const { result } = renderHook(() => libraryNavigation(router, testDetailHandoffs));

    result.current.navigateToPlaylist(playlist('p1'));

    expect(router.current()).toBe('/library/playlist/p1');
  });
});
