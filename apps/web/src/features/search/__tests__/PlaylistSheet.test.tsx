import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { hitOf, libraryPageOf, pageOf } from '@testing/searchFakes';
import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';

const PATH = '/search?q=first+light';
const OWNED = hitOf({ ownedTrackId: 'lib-1', ownedStatus: 'ready' });
const ADD_TO_PLAYLIST = /to a playlist/;
const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  identityKey: 'album-key-1',
  sources: [{ provider: 'deezer', externalId: '100' }],
});

describe('adding a found track to a playlist', () => {
  it('opens the playlist sheet for the library track behind the row, and closes it again', async () => {
    const user = renderSearch(
      portsWith({ search: () => Promise.resolve(pageOf({ results: [OWNED] })) }),
      PATH,
    );

    await user.click(await screen.findByRole('button', { name: 'Add First Light to a playlist' }));

    const sheet = screen.getByRole('dialog', { name: 'Playlist sheet' });
    expect(sheet).toHaveTextContent('First Light — Ada Artist [lib-1]');
    await user.click(within(sheet).getByRole('button', { name: 'Close sheet' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('offers it only for a track that is in the library', async () => {
    renderSearch(
      portsWith({
        search: () =>
          Promise.resolve(
            pageOf({
              results: [
                hitOf({ title: 'Not Saved' }),
                hitOf({
                  kind: 'album',
                  title: 'Some Album',
                  favoriteKey: 'fav-album',
                  ownedTrackId: 'lib-9',
                  sources: [{ provider: 'deezer', externalId: '200' }],
                }),
              ],
            }),
          ),
      }),
      PATH,
    );

    await screen.findByText('Not Saved');

    expect(screen.queryByRole('button', { name: ADD_TO_PLAYLIST })).not.toBeInTheDocument();
  });

  it('offers it on the library tracks listed on an album page', async () => {
    const user = renderDetail(
      '/album/deezer/100?q=dawn+ada+artist',
      portsResolving(ALBUM, {
        detail: {
          libraryTracks: () =>
            Promise.resolve(
              libraryPageOf({
                total: 1,
                items: [
                  {
                    id: 'lib-2',
                    title: 'Held Track',
                    artist: 'Ada Artist',
                    album: 'Dawn',
                    durationSeconds: null,
                    status: 'ready',
                  },
                ],
              }),
            ),
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Add Held Track to a playlist' }));

    expect(screen.getByRole('dialog', { name: 'Playlist sheet' })).toHaveTextContent(
      'Held Track — Ada Artist [lib-2]',
    );
  });
});
