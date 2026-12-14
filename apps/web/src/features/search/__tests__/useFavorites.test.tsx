import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import type { FavoriteEntry, FavoriteRef } from '@features/search/core/hit';
import { hitOf, pageOf } from '@testing/searchFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PLAYLIST = hitOf({
  kind: 'playlist',
  title: 'Road Trip',
  favoriteKey: 'fav-playlist',
  sources: [{ provider: 'deezer', externalId: '77' }],
});

function recordingFavorites() {
  const sent: { wanted: 'add' | 'remove'; ref: FavoriteRef }[] = [];
  let stored: readonly FavoriteEntry[] = [];
  return {
    sent,
    port: {
      list: () => Promise.resolve({ items: stored, total: stored.length }),
      add: (ref: FavoriteRef) => {
        sent.push({ wanted: 'add', ref });
        stored = [{ ...ref, key: 'fav-playlist' }];
        return Promise.resolve();
      },
      remove: (ref: FavoriteRef) => {
        sent.push({ wanted: 'remove', ref });
        stored = [];
        return Promise.resolve();
      },
    },
  };
}

describe('favouriting a playlist found in Search', () => {
  it('sends kind playlist, shows the heart as a favourite, and sends kind playlist to remove it', async () => {
    const favorites = recordingFavorites();
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(pageOf({ results: [PLAYLIST] })) },
        { favorites: favorites.port },
      ),
      '/search?q=road+trip',
    );

    await user.click(await screen.findByRole('button', { name: 'Add Road Trip to favourites' }));

    const filled = await screen.findByRole('button', { name: 'Remove Road Trip from favourites' });
    expect(filled).toHaveAttribute('aria-pressed', 'true');
    expect(favorites.sent[0]?.ref.kind).toBe('playlist');

    await user.click(filled);

    expect(
      await screen.findByRole('button', { name: 'Add Road Trip to favourites' }),
    ).toHaveAttribute('aria-pressed', 'false');
    expect(favorites.sent.map((call) => [call.wanted, call.ref.kind])).toEqual([
      ['add', 'playlist'],
      ['remove', 'playlist'],
    ]);
  });
});
