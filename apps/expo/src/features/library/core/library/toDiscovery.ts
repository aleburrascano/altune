import type { AlbumGroup, ArtistGroup } from '@features/library/core/library/groups';
import type { DiscoveryResult } from '@shared/catalog';

export function albumToDiscoveryResult(album: AlbumGroup): DiscoveryResult {
  return {
    kind: 'album',
    title: album.album,
    subtitle: album.artist,
    identity_key: album.identity_key,
    image_url: album.artwork_url,
    confidence: 'high',
    sources: [],
    extras: {
      ...(album.year != null ? { year: album.year } : undefined),
      track_count: album.track_count,
    },
  };
}

export function artistToDiscoveryResult(artist: ArtistGroup): DiscoveryResult {
  return {
    kind: 'artist',
    title: artist.artist,
    subtitle: null,
    identity_key: artist.identity_key,
    image_url: artist.artwork_url,
    confidence: 'high',
    sources: [],
    extras: {},
  };
}
