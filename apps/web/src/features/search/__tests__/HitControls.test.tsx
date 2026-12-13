import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import { hitOf, pageOf } from '@testing/searchFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/search?q=first+light';
const OWNED = hitOf({ ownedTrackId: 'lib-1', ownedStatus: 'ready' });
const ADD_TO_PLAYLIST = /to a playlist/;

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

    await screen.findByText('Not Saved', OUTSIDE_ARTWORK);

    expect(screen.queryByRole('button', { name: ADD_TO_PLAYLIST })).not.toBeInTheDocument();
  });
});
