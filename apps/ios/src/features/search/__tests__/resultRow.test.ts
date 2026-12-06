import { asFavoriteKey } from '@shared/catalog';
import { toResultRowModel, toResultRowModels } from '@features/search/core/resultRow';
import { toFavoriteTarget } from '@features/search/core/favorites';
import { resultFixture } from '@features/search/__tests__/fixtures';

const POSITION = 3;

describe('toResultRowModel()', () => {
  it('copies what the row shows and forwards the tapped result with its position', () => {
    const picked = resultFixture({ title: 'Song', subtitle: 'Band', image_url: 'https://i/1' });
    const onTap = jest.fn();

    const row = toResultRowModel(picked, POSITION, onTap);
    row.onPress();

    expect(row.title).toBe('Song');
    expect(row.subtitle).toBe('Band');
    expect(row.imageUrl).toBe('https://i/1');
    expect(row.kind).toBe('track');
    expect(onTap).toHaveBeenCalledWith(picked, POSITION);
  });

  it('uses null for a missing image and subtitle', () => {
    const row = toResultRowModel(resultFixture(), 0, jest.fn());

    expect(row.imageUrl).toBeNull();
    expect(row.subtitle).toBeNull();
  });

  it('has no favorite without a favorite key and a target built from one with a key', () => {
    expect(toResultRowModel(resultFixture(), 0, jest.fn()).favorite).toBeNull();

    const favoriteKey = asFavoriteKey('track:abc');
    const row = toResultRowModel(
      resultFixture({ favorite_key: favoriteKey, title: 'Song', subtitle: null }),
      0,
      jest.fn(),
    );

    expect(row.favorite).toEqual({
      kind: 'track',
      favoriteKey,
      title: 'Song',
      subtitle: '',
      imageUrl: undefined,
    });
    expect(row.favorite && toFavoriteTarget(row.favorite)).toEqual({
      kind: 'track',
      favorite_key: favoriteKey,
      title: 'Song',
      subtitle: '',
      image_url: undefined,
    });
  });

  it('offers a preview url for a track that has one and none for an album', () => {
    const extras = { preview_url: 'https://p/1.mp3' };

    expect(toResultRowModel(resultFixture({ extras }), 0, jest.fn()).previewUrl).toBe(
      'https://p/1.mp3',
    );
    expect(
      toResultRowModel(resultFixture({ kind: 'album', extras }), 0, jest.fn()).previewUrl,
    ).toBeNull();
  });
});

describe('toResultRowModels()', () => {
  it('numbers the rows by position', () => {
    const onTap = jest.fn();
    const first = resultFixture({ title: 'A' });
    const second = resultFixture({ title: 'B' });

    const rows = toResultRowModels([first, second], onTap);
    rows[1]?.onPress();

    expect(rows.map((row) => row.title)).toEqual(['A', 'B']);
    expect(onTap).toHaveBeenCalledWith(second, 1);
  });
});
