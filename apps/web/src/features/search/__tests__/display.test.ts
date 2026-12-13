import { hitKey, hitLine, kindPlural } from '@features/search/core/display';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const THIRD_ROW = 2;

describe('display', () => {
  it('words the kind, with a fallback for one it does not know', () => {
    expect(hitLine(hitOf({ kind: 'other', subtitle: null }))).toBe('Result');
    expect(kindPlural('album')).toBe('Albums');
    expect(kindPlural('other')).toBe('More results');
  });

  it('describes a track with its guests, an album with its year and an artist alone', () => {
    expect(hitLine(hitOf({ featuredArtists: [{ name: 'Bo', role: 'featured' }] }))).toBe(
      'Song · Ada Artist feat. Bo',
    );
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
