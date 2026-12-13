import {
  albumPath,
  artistPath,
  featuringPath,
  playlistPath,
  trackAlbumPath,
  trackArtistPath,
} from '@features/library/core/routes';
import { albumOf, artistOf, playlistOf, trackOf } from '@testing/libraryFakes';
import { describe, expect, it } from 'vitest';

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
});

describe('the addresses of the album and artist of a track', () => {
  it('builds them from the track keys, with the names as the hint', () => {
    const track = trackOf({ albumKey: 'a/b', album: 'Dawn', artist: 'Ada', artistKey: 'k 1' });

    expect(trackAlbumPath(track)).toBe('/library/albums/a%2Fb?title=Dawn');
    expect(trackArtistPath(track)).toBe('/library/artists/k%201?title=Ada');
  });

  it('never puts an artwork or a year in an address', () => {
    const withArt = albumPath(albumOf({ artworkUrl: 'https://img.example.com/a.jpg', year: 2001 }));

    expect(withArt).not.toContain('art=');
    expect(withArt).not.toContain('year=');
    expect(artistPath(artistOf({ artworkUrl: 'https://img.example.com/a.jpg' }))).not.toContain(
      'art=',
    );
  });

  it('hints the album artist the server sent, so a compilation is not titled by one song artist', () => {
    const compilation = trackOf({ artist: 'Ada', albumArtist: 'Various Artists' });

    expect(trackAlbumPath(compilation)).toContain('by=Various+Artists');
    expect(trackAlbumPath(compilation)).not.toContain('by=Ada');
  });

  it('sends no album artist hint when the server sent none', () => {
    expect(trackAlbumPath(trackOf({ artist: 'Ada', albumArtist: null }))).not.toContain('by=');
  });

  it('addresses a featured artist by every key the server sent', () => {
    expect(featuringPath({ name: 'Guest Star', mbid: 'm-1', deezerId: 42 })).toBe(
      '/library/featuring?name=Guest+Star&mbid=m-1&deezer_id=42',
    );
    expect(featuringPath({ name: 'Solo', mbid: null, deezerId: null })).toBe(
      '/library/featuring?name=Solo',
    );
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
