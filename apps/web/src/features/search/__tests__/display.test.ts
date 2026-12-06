import { describe, expect, it } from 'vitest';
import { formatDuration, hitKey, hitLine, kindPlural } from '@features/search/core/display';
import { hitOf } from '@testing/searchFakes';

const THIRD_ROW = 2;
const SECONDS = 185;
const FRACTIONAL = 215.9;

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
