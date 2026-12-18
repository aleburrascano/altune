import { guestsOf, releasedYear } from '@features/search/core/enrichment';
import type { FeaturedArtist } from '@features/search/core/hit';
import { creditsOf, hitOf, releaseFactsOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const MB_YEAR = 2019;
const HIT_YEAR = 2021;

describe('the year and guests a detail page shows', () => {
  it('prefers the MusicBrainz year, then the result year', () => {
    const hit = hitOf({ year: HIT_YEAR });

    expect(
      releasedYear(hit, { releaseFacts: releaseFactsOf({ year: MB_YEAR }), credits: undefined }),
    ).toBe(MB_YEAR);
    expect(
      releasedYear(hit, { releaseFacts: releaseFactsOf({ year: null }), credits: undefined }),
    ).toBe(HIT_YEAR);
    expect(releasedYear(hit, { releaseFacts: undefined, credits: undefined })).toBe(HIT_YEAR);
  });

  it('prefers the guests the result carries, then Deezer', () => {
    const dee: FeaturedArtist = { name: 'Dee', role: 'featured' };
    const own: FeaturedArtist = { name: 'Own', role: 'featured' };
    const deezer = creditsOf({ featuredArtists: [dee] });

    expect(
      guestsOf(hitOf({ featuredArtists: [own] }), { releaseFacts: undefined, credits: deezer }),
    ).toEqual([own]);
    expect(guestsOf(hitOf(), { releaseFacts: undefined, credits: deezer })).toEqual([dee]);
    expect(guestsOf(hitOf(), { releaseFacts: undefined, credits: undefined })).toEqual([]);
  });
});
