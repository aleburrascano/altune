import { guestsOf, releasedYear } from '@features/search/core/enrichment';
import type { FeaturedArtist, OwnedStatus } from '@features/search/core/hit';
import { artistUnreleasedPath } from '@features/search/core/routes';
import {
  pendingPollInterval,
  pollBudgetSpent,
  unreleasedAsHit,
  unreleasedCardState,
} from '@features/search/core/unreleased';
import type { Fields } from '@shared/apiClient';
import { fieldsOf, numberOf, oneOf, textOf, textOrNull } from '@shared/apiClient';
import { deezerOf, hitOf, musicBrainzOf, unreleasedHitOf } from '@testing/searchFakes';
import { loadCases, namedRows } from '@testing/testCases';
import { describe, expect, it } from 'vitest';

const OWNED: readonly OwnedStatus[] = ['pending', 'ready', 'failed', 'unknown'];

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

const CARD_CASES = loadCases('search', 'unreleased-card.json');

function textOrNullIn(fields: Fields, key: string): string | null {
  return textOrNull(fields[key], key);
}

function cardTrack(spec: Fields) {
  const links = Array.from({ length: numberOf(spec.audioLinks, 'audioLinks') }, (_, index) => ({
    provider: 'youtube',
    externalId: `v${String(index)}`,
  }));
  const status = textOrNullIn(spec, 'ownedStatus');
  return unreleasedHitOf({
    audioLinks: links,
    openUrl: textOrNullIn(spec, 'openUrl'),
    geniusUrl: textOrNullIn(spec, 'geniusUrl'),
    ownedTrackId: textOrNullIn(spec, 'ownedTrackId'),
    ownedStatus: status === null ? null : oneOf(status, OWNED, 'unknown'),
  });
}

describe('the unreleased card: the cases shared with the Swift app', () => {
  it.each(namedRows(CARD_CASES, 'state'))('%s', (_name, row) => {
    const track = cardTrack(fieldsOf(row.track, 'track'));

    expect(unreleasedCardState(track, textOrNullIn(row, 'artistName'))).toBe(
      textOf(row.expect, 'expect'),
    );
  });

  it.each(namedRows(CARD_CASES, 'asResult'))('%s', (_name, row) => {
    const spec = fieldsOf(row.track, 'track');
    const track = unreleasedHitOf({
      title: textOf(spec.title, 'title'),
      bestVersionTitle: textOrNullIn(spec, 'bestVersionTitle'),
      identityKey: textOf(spec.identityKey, 'identityKey'),
      coverUrl: textOrNullIn(spec, 'coverUrl'),
    });
    const expected = fieldsOf(row.expect, 'expect');

    const saved = unreleasedAsHit(track, textOrNullIn(row, 'artistName'));

    expect(saved).toMatchObject({
      kind: textOf(expected.kind, 'kind'),
      title: textOf(expected.title, 'title'),
      subtitle: textOrNullIn(expected, 'subtitle'),
      album: textOf(expected.album, 'album'),
      identityKey: textOf(expected.identityKey, 'identityKey'),
      imageUrl: textOrNullIn(expected, 'imageUrl'),
      confidence: textOf(expected.confidence, 'confidence'),
    });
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
