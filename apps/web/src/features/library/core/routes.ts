import type {
  AlbumGroup,
  ArtistGroup,
  FeaturedArtist,
  LibraryTrack,
  Playlist,
} from '@features/library/core/types';

export const LIBRARY_PATH = '/library';

export const LIBRARY_ROUTE_PATTERNS = {
  album: '/library/albums/:identityKey',
  artist: '/library/artists/:identityKey',
  playlist: '/library/playlists/:playlistId',
  featuring: '/library/featuring',
} as const;

export const TITLE_PARAM = 'title';
export const SUBTITLE_PARAM = 'by';

interface GroupHint {
  readonly title: string;
  readonly subtitle: string | null;
}

function withHint(path: string, group: GroupHint): string {
  const hint = new URLSearchParams({ [TITLE_PARAM]: group.title });
  if (group.subtitle !== null) hint.set(SUBTITLE_PARAM, group.subtitle);
  return `${path}?${hint.toString()}`;
}

export function albumPath(album: AlbumGroup): string {
  return withHint(`${LIBRARY_PATH}/albums/${encodeURIComponent(album.identityKey)}`, {
    title: album.album,
    subtitle: album.artist,
  });
}

export function artistPath(artist: ArtistGroup): string {
  return withHint(`${LIBRARY_PATH}/artists/${encodeURIComponent(artist.identityKey)}`, {
    title: artist.artist,
    subtitle: null,
  });
}

export function trackAlbumPath(track: LibraryTrack): string | null {
  if (track.albumKey === null || track.album === null) return null;
  return withHint(`${LIBRARY_PATH}/albums/${encodeURIComponent(track.albumKey)}`, {
    title: track.album,
    subtitle: track.albumArtist,
  });
}

export function featuringPath(artist: FeaturedArtist): string {
  const query = new URLSearchParams();
  if (artist.name !== null) query.set('name', artist.name);
  if (artist.mbid !== null) query.set('mbid', artist.mbid);
  if (artist.deezerId !== null) query.set('deezer_id', String(artist.deezerId));
  return `${LIBRARY_ROUTE_PATTERNS.featuring}?${query.toString()}`;
}

export function trackArtistPath(track: LibraryTrack): string | null {
  if (track.artistKey === null) return null;
  return withHint(`${LIBRARY_PATH}/artists/${encodeURIComponent(track.artistKey)}`, {
    title: track.artist,
    subtitle: null,
  });
}

export function playlistPath(playlist: Playlist): string {
  return `${LIBRARY_PATH}/playlists/${encodeURIComponent(playlist.id)}`;
}
