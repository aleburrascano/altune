import type { AlbumGroup, ArtistGroup, Playlist } from '@features/library/core/types';

export const LIBRARY_PATH = '/library';

export const LIBRARY_ROUTE_PATTERNS = {
  album: '/library/albums/:identityKey',
  artist: '/library/artists/:identityKey',
  playlist: '/library/playlists/:playlistId',
  featuring: '/library/featuring',
} as const;

const SEARCH_HREF = '/search';

export function searchPath(text: string): string {
  return `${SEARCH_HREF}?${new URLSearchParams({ q: text }).toString()}`;
}

export const TITLE_PARAM = 'title';
export const SUBTITLE_PARAM = 'by';

function withHint(path: string, title: string, subtitle: string | null): string {
  const hint = new URLSearchParams({ [TITLE_PARAM]: title });
  if (subtitle !== null) hint.set(SUBTITLE_PARAM, subtitle);
  return `${path}?${hint.toString()}`;
}

export function albumPath(album: AlbumGroup): string {
  return withHint(
    `${LIBRARY_PATH}/albums/${encodeURIComponent(album.identityKey)}`,
    album.album,
    album.artist,
  );
}

export function artistPath(artist: ArtistGroup): string {
  return withHint(
    `${LIBRARY_PATH}/artists/${encodeURIComponent(artist.identityKey)}`,
    artist.artist,
    null,
  );
}

export function playlistPath(playlist: Playlist): string {
  return `${LIBRARY_PATH}/playlists/${encodeURIComponent(playlist.id)}`;
}
