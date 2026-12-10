import { describe, expect, it } from 'vitest';
import { albumPath, artistPath, playlistPath, searchPath } from '@features/library/core/routes';
import { albumOf, artistOf, playlistOf } from '@testing/libraryFakes';

describe('library addresses', () => {
  it('carries the identity key in the path and the names as a hint, encoded', () => {
    expect(albumPath(albumOf({ identityKey: 'a/b c', album: 'Dawn & Dusk', artist: 'Ada' }))).toBe(
      '/library/albums/a%2Fb%20c?title=Dawn+%26+Dusk&by=Ada',
    );
    expect(artistPath(artistOf({ identityKey: 'k-1', artist: 'Ada Artist' }))).toBe(
      '/library/artists/k-1?title=Ada+Artist',
    );
    expect(playlistPath(playlistOf({ id: 'p 1' }))).toBe('/library/playlists/p%201');
  });

  it('hands a name to the search page as its query, encoded', () => {
    expect(searchPath('Guest & Co')).toBe('/search?q=Guest+%26+Co');
  });
});
