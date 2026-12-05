import { kindLabel, resultKey, resultSecondaryLine } from '@features/search/core/resultDisplay';
import { resultFixture } from '@features/search/__tests__/fixtures';
import type { DiscoveryKind } from '@shared/catalog';

const BANNED_NOUN = /song/i;
const SECOND_INDEX = 2;
const THIRD_INDEX = 3;
const FIFTH_INDEX = 5;

describe('kindLabel renders the user-facing kind label', () => {
  const cases: [DiscoveryKind, string, string][] = [
    ['artist', 'Artist', 'Artists'],
    ['album', 'Album', 'Albums'],
    ['track', 'Track', 'Tracks'],
  ];

  it.each(cases)('labels %s as singular by default', (kind, singular) => {
    expect(kindLabel(kind)).toBe(singular);
  });

  it.each(cases)('labels %s as singular when plural is explicitly false', (kind, singular) => {
    expect(kindLabel(kind, { plural: false })).toBe(singular);
  });

  it.each(cases)('labels %s as plural when plural is true', (kind, _singular, plural) => {
    expect(kindLabel(kind, { plural: true })).toBe(plural);
  });

  it('never surfaces the banned noun for the track kind', () => {
    expect(kindLabel('track')).not.toMatch(BANNED_NOUN);
    expect(kindLabel('track', { plural: true })).not.toMatch(BANNED_NOUN);
  });
});

describe('resultKey builds a stable key with source-aware fallbacks', () => {
  it('uses kind, first provider and external id when a source with an id is present', () => {
    const key = resultKey(
      resultFixture({
        kind: 'album',
        sources: [{ provider: 'tidal', external_id: 'abc', url: 'u' }],
      }),
      THIRD_INDEX,
    );

    expect(key).toBe('album-tidal-abc');
  });

  it('falls back to title and index when the first source has an empty external id', () => {
    const key = resultKey(
      resultFixture({
        kind: 'track',
        title: 'Karma Police',
        sources: [{ provider: 'spotify', external_id: '', url: 'u' }],
      }),
      SECOND_INDEX,
    );

    expect(key).toBe('track-spotify-Karma Police-2');
  });

  it('falls back to a placeholder provider and title-index when there is no source', () => {
    const key = resultKey(
      resultFixture({ kind: 'artist', title: 'Thom Yorke', sources: [] }),
      FIFTH_INDEX,
    );

    expect(key).toBe('artist-x-Thom Yorke-5');
  });
});

describe('resultSecondaryLine', () => {
  it('shows only the kind for an artist, ignoring its subtitle', () => {
    const line = resultSecondaryLine(resultFixture({ kind: 'artist', subtitle: 'Genre' }));

    expect(line).toBe('Artist');
  });

  it('joins kind, artist and year for an album', () => {
    const line = resultSecondaryLine(
      resultFixture({ kind: 'album', subtitle: 'Band', extras: { year: 1999 } }),
    );

    expect(line).toBe('Album · Band · 1999');
  });

  it('accepts a string year and drops a non-scalar year for an album', () => {
    const stringYear = resultSecondaryLine(
      resultFixture({ kind: 'album', subtitle: null, extras: { year: '2004' } }),
    );
    const objectYear = resultSecondaryLine(
      resultFixture({ kind: 'album', subtitle: 'Band', extras: { year: { v: 1 } } }),
    );

    expect(stringYear).toBe('Album · 2004');
    expect(objectYear).toBe('Album · Band');
  });

  it('appends featured guests to a track artist', () => {
    const line = resultSecondaryLine(
      resultFixture({
        subtitle: 'Lead',
        extras: { featured_artists: ['Guest A', { name: 'Guest B' }] },
      }),
    );

    expect(line).toBe('Track · Lead, Guest A, Guest B');
  });

  it('omits the artist segment for a track without a subtitle', () => {
    const line = resultSecondaryLine(resultFixture({ extras: { featured_artists: ['Guest'] } }));

    expect(line).toBe('Track');
  });

  it('counts extra versions beyond the first, pluralising above one', () => {
    const single = resultSecondaryLine(resultFixture({ extras: { variant_count: 2 } }));
    const plural = resultSecondaryLine(resultFixture({ extras: { variant_count: 4 } }));
    const none = resultSecondaryLine(resultFixture({ extras: { variant_count: 1 } }));

    expect(single).toBe('Track · +1 version');
    expect(plural).toBe('Track · +3 versions');
    expect(none).toBe('Track');
  });
});
