import { artistUnreleasedPath, detailPath, sameSource } from '@features/search/core/routes';
import { searchPath } from '@shared/routes';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

describe('the address of a search or a result', () => {
  it('keeps the query in the address and drops it when empty', () => {
    expect(searchPath('first light')).toBe('/search?q=first+light');
    expect(searchPath('')).toBe('/search');
  });

  it('builds a detail address from the first source with an id, with a way to find it again', () => {
    const hit = hitOf({
      kind: 'album',
      title: 'Dawn',
      subtitle: 'Ada Artist',
      sources: [
        { provider: 'deezer', externalId: '' },
        { provider: 'itunes', externalId: 'a/b' },
      ],
    });

    expect(detailPath(hit)).toBe('/album/itunes/a%2Fb?q=Dawn+Ada+Artist');
  });

  it('finds a result with no subtitle again by its title alone', () => {
    expect(detailPath(hitOf({ subtitle: null }))).toBe('/track/deezer/100?q=First+Light');
  });

  it('carries the search a result came from, and no empty one', () => {
    expect(detailPath(hitOf(), 's-1')).toBe('/track/deezer/100?q=First+Light+Ada+Artist&sid=s-1');
    expect(detailPath(hitOf(), '')).toBe('/track/deezer/100?q=First+Light+Ada+Artist');
  });

  it('matches a result by any of its sources, and only when provider and id both match', () => {
    const hit = hitOf({
      sources: [
        { provider: 'deezer', externalId: '100' },
        { provider: 'itunes', externalId: '7' },
      ],
    });

    expect(sameSource(hit, { provider: 'itunes', externalId: '7' })).toBe(true);
    expect(sameSource(hit, { provider: 'itunes', externalId: '100' })).toBe(false);
  });

  it('has no page for a kind it does not know or a result with no source', () => {
    expect(detailPath(hitOf({ kind: 'other' }))).toBeNull();
    expect(detailPath(hitOf({ sources: [] }))).toBeNull();
  });

  it('matches a result to a path by provider and id, not by name', () => {
    const hit = hitOf({ title: 'Other Name' });

    expect(sameSource(hit, { provider: 'deezer', externalId: '100' })).toBe(true);
    expect(sameSource(hit, { provider: 'deezer', externalId: '101' })).toBe(false);
  });

  it('puts the unreleased segment of an artist page before the query', () => {
    expect(artistUnreleasedPath('/artist/deezer/1?q=ada')).toBe(
      '/artist/deezer/1/unreleased?q=ada',
    );
    expect(artistUnreleasedPath('/artist/deezer/1')).toBe('/artist/deezer/1/unreleased');
  });
});
