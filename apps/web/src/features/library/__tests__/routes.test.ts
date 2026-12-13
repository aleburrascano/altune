import { albumPath, artistPath, playlistPath } from '@features/library/core/routes';
import { albumOf, artistOf, playlistOf } from '@testing/libraryFakes';
import { describe, expect, it } from 'vitest';

describe('library addresses', () => {
  it('carries the identity key in the path and the names as a hint, encoded', () => {
    expect(albumPath(albumOf({ identityKey: 'a/b c', album: 'Dawn & Dusk', artist: 'Ada' }))).toBe(
      '/library/albums/a%2Fb%20c?title=Dawn+%26+Dusk&by=Ada&year=1999',
    );
    expect(artistPath(artistOf({ identityKey: 'k-1', artist: 'Ada Artist' }))).toBe(
      '/library/artists/k-1?title=Ada+Artist',
    );
    expect(playlistPath(playlistOf({ id: 'p 1' }))).toBe('/library/playlists/p%201');
  });
});
