import { guestsOf, releasedYear } from '@features/search/core/enrichment';
import type { FeaturedArtist } from '@features/search/core/hit';
import { deezerOf, hitOf, musicBrainzOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const MB_YEAR = 2019;
const HIT_YEAR = 2021;

describe('enrichment', () => {
  it('prefers the MusicBrainz year, then the result year', () => {
    const hit = hitOf({ year: HIT_YEAR });

    expect(
      releasedYear(hit, { musicBrainz: musicBrainzOf({ year: MB_YEAR }), deezer: undefined }),
    ).toBe(MB_YEAR);
    expect(
      releasedYear(hit, { musicBrainz: musicBrainzOf({ year: null }), deezer: undefined }),
    ).toBe(HIT_YEAR);
    expect(releasedYear(hit, { musicBrainz: undefined, deezer: undefined })).toBe(HIT_YEAR);
  });

  it('prefers the guests the result carries, then Deezer', () => {
    const dee: FeaturedArtist = { name: 'Dee', role: 'featured' };
    const own: FeaturedArtist = { name: 'Own', role: 'featured' };
    const deezer = deezerOf({ featuredArtists: [dee] });

    expect(guestsOf(hitOf({ featuredArtists: [own] }), { musicBrainz: undefined, deezer })).toEqual(
      [own],
    );
    expect(guestsOf(hitOf(), { musicBrainz: undefined, deezer })).toEqual([dee]);
    expect(guestsOf(hitOf(), { musicBrainz: undefined, deezer: undefined })).toEqual([]);
  });
});
