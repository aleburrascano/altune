import {
  artistUnreleasedPath,
  detailPath,
  sameSource,
  searchPath,
} from '@features/search/core/routes';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

describe('routes', () => {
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
