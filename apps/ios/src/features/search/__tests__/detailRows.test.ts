import { toAlbumCard, toAlbumCards, toTrackRow } from '@features/search/core/detailRows';
import { resultFixture } from '@features/search/__tests__/fixtures';

const INDEX = 2;
const TRACK_COUNT = 11;

function deps() {
  return {
    ownedFor: jest.fn(() => null),
    isSavingInBatch: jest.fn(() => true),
    onTrackPress: jest.fn(),
    onQuickSave: jest.fn(),
  };
}

describe('toTrackRow()', () => {
  it('keys the row by its first source and routes taps to the track', () => {
    const track = resultFixture({ title: 'Dreams' });
    const rowDeps = deps();

    const row = toTrackRow(track, { index: INDEX, fallbackKey: 'fb' }, rowDeps);
    row.onPress();
    row.onQuickSave();

    expect(row.key).toBe('ext-1');
    expect(row.index).toBe(INDEX);
    expect(row.title).toBe('Dreams');
    expect(row.savingInBatch).toBe(true);
    expect(rowDeps.onTrackPress).toHaveBeenCalledWith(track);
    expect(rowDeps.onQuickSave).toHaveBeenCalledWith(track);
  });

  it('falls back to the given key when the track has no source', () => {
    const row = toTrackRow(resultFixture({ sources: [] }), { index: 0, fallbackKey: 'fb' }, deps());

    expect(row.key).toBe('fb');
  });
});

describe('toAlbumCard()', () => {
  it('reads the record type and track count and routes the press to the album', () => {
    const album = resultFixture({
      kind: 'album',
      title: 'Rumours',
      extras: { record_type: 'album', track_count: TRACK_COUNT },
    });
    const onAlbumPress = jest.fn();

    const card = toAlbumCard(album, 0, onAlbumPress);
    card.onPress();

    expect(card.key).toBe('Rumours-ext-1');
    expect(card.recordType).toBe('album');
    expect(card.trackCount).toBe(TRACK_COUNT);
    expect(onAlbumPress).toHaveBeenCalledWith(album);
  });

  it('keys a sourceless album by its index', () => {
    const cards = toAlbumCards(
      [resultFixture({ kind: 'album', title: 'X', sources: [] })],
      jest.fn(),
    );

    expect(cards[0]?.key).toBe('X-0');
  });
});
