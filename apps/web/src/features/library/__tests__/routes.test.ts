import {
  albumPath,
  artistPath,
  playlistPath,
  trackAlbumPath,
  trackArtistPath,
} from '@features/library/core/routes';
import { albumOf, artistOf, playlistOf, trackOf } from '@testing/libraryFakes';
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

describe('the addresses of the album and artist of a track', () => {
  it('builds them from the track keys, with the names as the hint', () => {
    const track = trackOf({ albumKey: 'a/b', album: 'Dawn', artist: 'Ada', artistKey: 'k 1' });

    expect(trackAlbumPath(track)).toBe('/library/albums/a%2Fb?title=Dawn&by=Ada');
    expect(trackArtistPath(track)).toBe('/library/artists/k%201?title=Ada');
  });

  it('has no address for a key the server did not send', () => {
    const legacy = trackOf({ albumKey: null, artistKey: null });

    expect(trackAlbumPath(legacy)).toBeNull();
    expect(trackArtistPath(legacy)).toBeNull();
  });

  it('has no album address for a track without an album name', () => {
    expect(trackAlbumPath(trackOf({ album: null }))).toBeNull();
  });
});
