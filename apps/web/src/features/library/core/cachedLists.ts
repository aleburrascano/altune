import type {
  LibraryTrack,
  Playlist,
  PlaylistDetail,
  PlaylistPage,
} from '@features/library/core/types';

export function holds(pages: readonly PlaylistPage[], playlistId: string): Playlist | null {
  for (const page of pages) {
    const found = page.items.find((item) => item.id === playlistId);
    if (found !== undefined) return found;
  }
  return null;
}

export function isComplete(pages: readonly PlaylistPage[]): boolean {
  const last = pages.at(-1);
  if (last === undefined) return true;
  const loaded = pages.reduce((count, page) => count + page.items.length, 0);
  return loaded >= last.total;
}

function mapItems(
  pages: readonly PlaylistPage[],
  change: (item: Playlist) => Playlist,
): readonly PlaylistPage[] {
  return pages.map((page) => ({ ...page, items: page.items.map(change) }));
}

export function withName(
  pages: readonly PlaylistPage[],
  playlistId: string,
  name: string,
): readonly PlaylistPage[] {
  return mapItems(pages, (item) => (item.id === playlistId ? { ...item, name } : item));
}

export function withSummary(
  pages: readonly PlaylistPage[],
  summary: Playlist,
): readonly PlaylistPage[] {
  return mapItems(pages, (item) => (item.id === summary.id ? summary : item));
}

export function withoutPlaylist(
  pages: readonly PlaylistPage[],
  playlistId: string,
): readonly PlaylistPage[] {
  if (holds(pages, playlistId) === null) return pages;
  return pages.map((page) => ({
    items: page.items.filter((item) => item.id !== playlistId),
    total: Math.max(page.total - 1, 0),
  }));
}

export function summaryOf(detail: PlaylistDetail): Playlist {
  return {
    id: detail.id,
    name: detail.name,
    trackCount: detail.trackCount,
    artworkUrls: detail.artworkUrls,
    createdAt: detail.createdAt,
    updatedAt: detail.updatedAt,
  };
}

export function detailRenamed(detail: PlaylistDetail, name: string): PlaylistDetail {
  return detail.name === name ? detail : { ...detail, name };
}

export function detailWithout(detail: PlaylistDetail, trackIds: readonly string[]): PlaylistDetail {
  const tracks = detail.tracks.filter((track) => !trackIds.includes(track.id));
  if (tracks.length === detail.tracks.length) return detail;
  return { ...detail, tracks, trackCount: tracks.length };
}

export function detailReordered(
  detail: PlaylistDetail,
  trackIds: readonly string[],
): PlaylistDetail {
  const byId = new Map(detail.tracks.map((track): [string, LibraryTrack] => [track.id, track]));
  const tracks: LibraryTrack[] = [];
  for (const id of trackIds) {
    const track = byId.get(id);
    if (track === undefined) return detail;
    tracks.push(track);
  }
  if (tracks.length !== detail.tracks.length) return detail;
  return { ...detail, tracks };
}

export function listFollowsName(q: string, sort: 'recent' | 'az'): boolean {
  return q !== '' || sort === 'az';
}
