import { toDiscoverResultsModel } from '@features/search/core/discoverResults';
import { resultFixture } from '@features/search/__tests__/fixtures';

describe('toDiscoverResultsModel()', () => {
  const track = resultFixture({ title: 'T' });
  const album = resultFixture({ kind: 'album', title: 'A' });

  it('counts the results, groups rows by kind and positions them within their kind', () => {
    const onTap = jest.fn();
    const model = toDiscoverResultsModel(
      {
        results: [track, album],
        sections: [{ kind: 'album', items: [album], has_more: true }],
      },
      onTap,
    );

    model.rowsByKind.album[0]?.onPress();

    expect(model.count).toBe(model.rowsByKind.track.length + model.rowsByKind.album.length);
    expect(model.rowsByKind.track.map((row) => row.title)).toEqual(['T']);
    expect(model.sections[0]?.hasMore).toBe(true);
    expect(onTap).toHaveBeenCalledWith(album, 0);
  });

  it('puts the top result at position 0 and leaves it undefined when there is none', () => {
    const onTap = jest.fn();
    const withTop = toDiscoverResultsModel(
      { results: [track], sections: [], top_result: track },
      onTap,
    );
    withTop.topResult?.onPress();

    expect(onTap).toHaveBeenCalledWith(track, 0);
    expect(toDiscoverResultsModel({ results: [], sections: [] }, onTap).topResult).toBeUndefined();
  });
});
