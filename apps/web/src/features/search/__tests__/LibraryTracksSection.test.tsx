import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import { hitOf, libraryPageOf } from '@testing/searchFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const LIBRARY_TOTAL = 140;

const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  identityKey: 'album-key-1',
  sources: [{ provider: 'deezer', externalId: '100' }],
});

describe('the library tracks listed on an album page', () => {
  it('opens the playlist sheet with the library track to add', async () => {
    const user = renderDetail(
      '/album/youtube/MPREb_dawnAlbum01?q=dawn+ada+artist',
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

  it('says the list is cut when the server holds more than it sent', async () => {
    const track = {
      id: 'lib-2',
      title: 'Held Track',
      artist: 'Ada Artist',
      album: 'Dawn',
      durationSeconds: null,
      status: 'ready',
    } as const;
    renderDetail(
      '/album/youtube/MPREb_dawnAlbum01?q=dawn+ada+artist',
      portsResolving(ALBUM, {
        detail: {
          libraryTracks: () =>
            Promise.resolve(libraryPageOf({ total: LIBRARY_TOTAL, hasMore: true, items: [track] })),
        },
      }),
    );

    expect(
      await screen.findByText(`Showing the first 1 of ${String(LIBRARY_TOTAL)} songs.`),
    ).toBeVisible();
  });
});
