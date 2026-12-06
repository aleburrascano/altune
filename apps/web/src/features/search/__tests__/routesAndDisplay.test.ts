import { describe, expect, it } from 'vitest';
import { formatDuration, hitKey, hitLine, kindPlural } from '@features/search/core/display';
import { toNewTrack } from '@features/search/core/newTrack';
import { detailPath, sameSource, searchPath } from '@features/search/core/routes';
import { webUrlOrNull } from '@features/search/core/webUrl';
import { hitOf } from '@testing/searchFakes';

const THIRD_ROW = 2;
const SECONDS = 185;
const FRACTIONAL = 215.9;
const MANY_SOURCES = 20;
const SOURCE_CAP = 16;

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
});

describe('display', () => {
  it('formats a length as minutes and seconds', () => {
    expect(formatDuration(SECONDS)).toBe('3:05');
    expect(formatDuration(FRACTIONAL)).toBe('3:35');
    expect(formatDuration(-1)).toBe('0:00');
  });

  it('words the kind, with a fallback for one it does not know', () => {
    expect(hitLine(hitOf({ kind: 'other', subtitle: null }))).toBe('Result');
    expect(kindPlural('album')).toBe('Albums');
    expect(kindPlural('other')).toBe('More results');
  });

  it('describes a track with its guests, an album with its year and an artist alone', () => {
    expect(hitLine(hitOf({ featuredArtists: ['Bo'] }))).toBe('Track · Ada Artist feat. Bo');
    expect(hitLine(hitOf({ kind: 'album', title: 'Dawn', year: 1999 }))).toBe(
      'Album · Ada Artist · 1999',
    );
    expect(hitLine(hitOf({ kind: 'artist' }))).toBe('Artist');
  });

  it('keys a row by kind, provider and id', () => {
    expect(hitKey(hitOf(), 0)).toBe('track-deezer-100');
    expect(hitKey(hitOf({ sources: [] }), THIRD_ROW)).toBe('track-none-First Light-2');
  });
});

describe('what is sent to save a track', () => {
  it('whole seconds, at most 16 sources, none without an id', () => {
    const sources = Array.from({ length: MANY_SOURCES }, (_, index) => ({
      provider: 'deezer',
      externalId: String(index),
    }));

    const track = toNewTrack(
      hitOf({
        durationSeconds: FRACTIONAL,
        sources: [{ provider: 'x', externalId: '' }, ...sources],
      }),
    );

    expect(track.durationSeconds).toBe(Math.floor(FRACTIONAL));
    expect(track.sources).toHaveLength(SOURCE_CAP);
    expect(track.artist).toBe('Ada Artist');
  });

  it('sends an empty artist rather than null when the result has none', () => {
    expect(toNewTrack(hitOf({ subtitle: null })).artist).toBe('');
  });
});

describe('webUrlOrNull', () => {
  it.each([
    ['https://example.com/a.jpg', 'https://example.com/a.jpg'],
    ['javascript:alert(1)', null],
    ['not a url', null],
    ['', null],
    [null, null],
  ])('treats %s as %s', (text, expected) => {
    expect(webUrlOrNull(text)).toBe(expected);
  });
});
