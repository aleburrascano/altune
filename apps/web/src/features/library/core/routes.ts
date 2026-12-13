import type { AlbumGroup, ArtistGroup, LibraryTrack, Playlist } from '@features/library/core/types';

export const LIBRARY_PATH = '/library';

export const LIBRARY_ROUTE_PATTERNS = {
  album: '/library/albums/:identityKey',
  artist: '/library/artists/:identityKey',
  playlist: '/library/playlists/:playlistId',
  featuring: '/library/featuring',
} as const;

export const TITLE_PARAM = 'title';
export const SUBTITLE_PARAM = 'by';
export const YEAR_PARAM = 'year';
export const ARTWORK_PARAM = 'art';

interface GroupHint {
  readonly title: string;
  readonly subtitle: string | null;
  readonly year: number | null;
  readonly artworkUrl: string | null;
}

function withHint(path: string, group: GroupHint): string {
  const hint = new URLSearchParams({ [TITLE_PARAM]: group.title });
  if (group.subtitle !== null) hint.set(SUBTITLE_PARAM, group.subtitle);
  if (group.year !== null) hint.set(YEAR_PARAM, String(group.year));
  if (group.artworkUrl !== null) hint.set(ARTWORK_PARAM, group.artworkUrl);
  return `${path}?${hint.toString()}`;
}

export function albumPath(album: AlbumGroup): string {
  return withHint(`${LIBRARY_PATH}/albums/${encodeURIComponent(album.identityKey)}`, {
    title: album.album,
    subtitle: album.artist,
    year: album.year,
    artworkUrl: album.artworkUrl,
  });
}

export function artistPath(artist: ArtistGroup): string {
  return withHint(`${LIBRARY_PATH}/artists/${encodeURIComponent(artist.identityKey)}`, {
    title: artist.artist,
    subtitle: null,
    year: null,
    artworkUrl: artist.artworkUrl,
  });
}

export function trackAlbumPath(track: LibraryTrack): string | null {
  if (track.albumKey === null || track.album === null) return null;
  return withHint(`${LIBRARY_PATH}/albums/${encodeURIComponent(track.albumKey)}`, {
    title: track.album,
    subtitle: track.artist,
    year: null,
    artworkUrl: null,
  });
}

export function trackArtistPath(track: LibraryTrack): string | null {
  if (track.artistKey === null) return null;
  return withHint(`${LIBRARY_PATH}/artists/${encodeURIComponent(track.artistKey)}`, {
    title: track.artist,
    subtitle: null,
    year: null,
    artworkUrl: null,
  });
}

export function playlistPath(playlist: Playlist): string {
  return `${LIBRARY_PATH}/playlists/${encodeURIComponent(playlist.id)}`;
}
