import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import type { FavoriteEntry, FavoriteRef } from '@features/search/core/favorites';
import { deferred } from '@testing/fakeAuthSource';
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

describe('two favourite toggles in flight', () => {
  it('undoes only the toggle that failed, keeps the one that worked, and shows the error', async () => {
    const first = hitOf();
    const second = hitOf({ title: 'Dawn', identityKey: 'track-key-2', favoriteKey: 'fav-2' });
    const firstAnswer = deferred<undefined>();
    const lists = { asked: 0 };
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(pageOf({ results: [first, second] })) },
        {
          favorites: {
            list: () => {
              lists.asked += 1;
              return lists.asked === 1
                ? Promise.resolve({ items: [], total: 0 })
                : deferred<never>().promise;
            },
            add: (ref) =>
              ref.title === first.title
                ? firstAnswer.promise.then(() => Promise.reject(new Error('down')))
                : Promise.resolve(),
            remove: () => Promise.resolve(),
          },
        },
      ),
      '/search?q=first+light',
    );

    await user.click(await screen.findByRole('button', { name: 'Add First Light to favourites' }));
    await user.click(screen.getByRole('button', { name: 'Add Dawn to favourites' }));
    firstAnswer.resolve(undefined);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't favourite First Light.");
    expect(screen.getByRole('button', { name: 'Remove Dawn from favourites' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(screen.getByRole('button', { name: 'Add First Light to favourites' })).toHaveAttribute(
      'aria-pressed',
      'false',
    );
  });
});
