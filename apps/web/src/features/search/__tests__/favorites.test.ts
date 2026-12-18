import type { FavoriteEntry } from '@features/search/core/favorites';
import {
  applyFavoriteChange,
  favoriteEntryOf,
  favoriteKeysOf,
  isFavorite,
} from '@features/search/core/favorites';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const TOTAL = 3;

const ENTRY: FavoriteEntry = {
  key: 'k',
  kind: 'track',
  title: 'First Light',
  subtitle: null,
  imageUrl: null,
  source: null,
};

describe('the favourite saved for a result', () => {
  it('takes the first source that has an external id', () => {
    const hit = hitOf({
      sources: [
        { provider: 'deezer', externalId: '' },
        { provider: 'itunes', externalId: '8' },
      ],
    });

    expect(favoriteEntryOf(hit).source).toEqual({ provider: 'itunes', externalId: '8' });
  });

  it('never takes the provider "unknown"', () => {
    const hit = hitOf({
      sources: [
        { provider: 'unknown', externalId: '1' },
        { provider: 'deezer', externalId: '2' },
      ],
    });
    const onlyUnknown = hitOf({ sources: [{ provider: 'unknown', externalId: '1' }] });

    expect(favoriteEntryOf(hit).source).toEqual({ provider: 'deezer', externalId: '2' });
    expect(favoriteEntryOf(onlyUnknown).source).toBeNull();
  });
});

describe('the favourites list after a change', () => {
  it('puts an added favourite first and counts it once', () => {
    const list = { items: [ENTRY], total: TOTAL };
    const added = { ...ENTRY, key: 'new' };

    const once = applyFavoriteChange(list, { entry: added, wanted: 'add' });
    const twice = applyFavoriteChange(once, { entry: added, wanted: 'add' });

    expect(once.items.map((item) => item.key)).toEqual(['new', 'k']);
    expect(once.total).toBe(TOTAL + 1);
    expect(twice.total).toBe(TOTAL + 1);
  });

  it('drops a removed favourite and its count', () => {
    const removed = applyFavoriteChange(
      { items: [ENTRY], total: TOTAL },
      { entry: ENTRY, wanted: 'remove' },
    );

    expect(removed).toEqual({ items: [], total: TOTAL - 1 });
  });
});

describe('whether a result is a favourite', () => {
  it('is a favourite only when an entry has the result key', () => {
    expect(isFavorite(favoriteKeysOf([{ ...ENTRY, key: 'fav-1' }]), hitOf())).toBe(true);
    expect(isFavorite(favoriteKeysOf([{ ...ENTRY, key: 'fav-2' }]), hitOf())).toBe(false);
  });

  it('never matches a result with no key, even to an entry with none', () => {
    expect(isFavorite(favoriteKeysOf([{ ...ENTRY, key: '' }]), hitOf({ favoriteKey: '' }))).toBe(
      false,
    );
  });
});
