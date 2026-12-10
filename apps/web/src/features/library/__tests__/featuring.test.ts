import { describe, expect, it } from 'vitest';
import { featuredArtistOf, featuringKey, featuringTitle } from '@features/library/core/featuring';

function artistOf(query: string) {
  return featuredArtistOf(new URLSearchParams(query));
}

describe('the artist a featuring link names', () => {
  it('reads the name, the MusicBrainz id and the Deezer id', () => {
    expect(artistOf('name=Guest+Star&mbid=m-1&deezer_id=42')).toEqual({
      name: 'Guest Star',
      mbid: 'm-1',
      deezerId: 42,
    });
  });

  it('accepts a link with any one of them', () => {
    expect(artistOf('name=Guest')).toEqual({ name: 'Guest', mbid: null, deezerId: null });
    expect(artistOf('mbid=m-1')).toEqual({ name: null, mbid: 'm-1', deezerId: null });
    expect(artistOf('deezer_id=7')).toEqual({ name: null, mbid: null, deezerId: 7 });
  });

  it('treats a link with none, or with only blanks and bad ids, as incomplete', () => {
    expect(artistOf('')).toBeNull();
    expect(artistOf('name=+&mbid=&deezer_id=abc')).toBeNull();
    expect(artistOf('deezer_id=0')).toBeNull();
    expect(artistOf('deezer_id=99999999999999999999')).toBeNull();
  });

  it('keys by the most exact identity, and titles by the name when there is one', () => {
    expect(featuringKey({ name: 'A', mbid: 'm', deezerId: 1 })).toBe('mbid:m');
    expect(featuringKey({ name: 'A', mbid: null, deezerId: 1 })).toBe('dz:1');
    expect(featuringKey({ name: 'A', mbid: null, deezerId: null })).toBe('name:A');
    expect(featuringTitle({ name: 'A', mbid: null, deezerId: null })).toBe('A');
    expect(featuringTitle({ name: null, mbid: 'm', deezerId: null })).toBe('this artist');
  });
});
