import { describe, expect, it } from 'vitest';
import { guestsOf, releasedYear } from '@features/search/core/enrichment';
import { artistUnreleasedPath } from '@features/search/core/routes';
import { pendingPollInterval, pollBudgetSpent } from '@features/search/core/unreleased';
import { hitOf } from '@testing/searchFakes';

const PENDING = { items: [], pending: true };
const DONE = { items: [], pending: false };
const MB_YEAR = 2019;
const HIT_YEAR = 2021;
const POLL_MS = 10_000;
const LAST_POLL = 18;
const OVER_BUDGET = 19;

describe('unreleased polling', () => {
  it('polls every ten seconds while pending, for three minutes', () => {
    expect(pendingPollInterval(PENDING, 1)).toBe(POLL_MS);
    expect(pendingPollInterval(PENDING, LAST_POLL)).toBe(POLL_MS);
    expect(pendingPollInterval(PENDING, OVER_BUDGET)).toBe(false);
    expect(pendingPollInterval(DONE, 1)).toBe(false);
    expect(pendingPollInterval(undefined, 0)).toBe(false);
  });

  it('calls the budget spent only when it is still pending after the last poll', () => {
    expect(pollBudgetSpent(PENDING, OVER_BUDGET)).toBe(true);
    expect(pollBudgetSpent(PENDING, 1)).toBe(false);
    expect(pollBudgetSpent(DONE, OVER_BUDGET)).toBe(false);
  });
});

describe('the unreleased page address', () => {
  it('adds the segment before the query', () => {
    expect(artistUnreleasedPath('/artist/deezer/1?q=ada')).toBe(
      '/artist/deezer/1/unreleased?q=ada',
    );
    expect(artistUnreleasedPath('/artist/deezer/1')).toBe('/artist/deezer/1/unreleased');
  });
});

describe('enrichment', () => {
  it('prefers the MusicBrainz year, then the result year', () => {
    const hit = hitOf({ year: HIT_YEAR });

    expect(releasedYear(hit, { musicBrainz: { year: MB_YEAR }, deezer: undefined })).toBe(MB_YEAR);
    expect(releasedYear(hit, { musicBrainz: { year: null }, deezer: undefined })).toBe(HIT_YEAR);
    expect(releasedYear(hit, { musicBrainz: undefined, deezer: undefined })).toBe(HIT_YEAR);
  });

  it('prefers the guests the result carries, then Deezer', () => {
    const deezer = { featuredArtists: ['Dee'] };

    expect(
      guestsOf(hitOf({ featuredArtists: ['Own'] }), { musicBrainz: undefined, deezer }),
    ).toEqual(['Own']);
    expect(guestsOf(hitOf(), { musicBrainz: undefined, deezer })).toEqual(['Dee']);
    expect(guestsOf(hitOf(), { musicBrainz: undefined, deezer: undefined })).toEqual([]);
  });
});
