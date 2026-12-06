import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { hitOf, libraryPageOf } from '@testing/searchFakes';
import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';

const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  identityKey: 'album-key-1',
  sources: [{ provider: 'deezer', externalId: '100' }],
});

describe('the library tracks listed on an album page', () => {
  it('offer adding a track to a playlist', async () => {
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
