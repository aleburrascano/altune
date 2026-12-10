import type {
  PlaylistId,
  TrackId,
  ListPlaylistsResponse,
  PlaylistDetailResponse,
  PlaylistResponse,
  TrackResponse,
} from '@shared/catalog';
import { isRecord } from '@shared/apiClient';
import { playlistKeys } from '@shared/query';

import type { EventCache } from '@shared/events/core/eventCache';

interface PlaylistPages {
  pages: readonly ListPlaylistsResponse[];
  pageParams: readonly number[];
}

function revisePlaylistEverywhere(
  cache: EventCache,
  playlistId: PlaylistId,
  revise: (playlist: PlaylistResponse) => PlaylistResponse,
): void {
  function reviseOne(p: PlaylistResponse): PlaylistResponse {
    return p.id === playlistId ? revise(p) : p;
  }

  cache.setQueryData<ListPlaylistsResponse>(playlistKeys.list, (prev) =>
    prev ? { ...prev, items: prev.items.map(reviseOne) } : prev,
  );
  cache.setQueriesData<PlaylistPages>({ queryKey: playlistKeys.paged }, (prev) =>
    prev
      ? {
          ...prev,
          pages: prev.pages.map((page) => ({ ...page, items: page.items.map(reviseOne) })),
        }
      : prev,
  );
}

export function patchPlaylistName(cache: EventCache, playlistId: PlaylistId, name: string): void {
  cache.setQueryData<PlaylistDetailResponse>(playlistKeys.detail(playlistId), (prev) =>
    prev ? { ...prev, name } : prev,
  );
  revisePlaylistEverywhere(cache, playlistId, (p) => ({ ...p, name }));
}

function reviseTrackCountEverywhere(
  cache: EventCache,
  playlistId: PlaylistId,
  nextCount: (current: number) => number,
): void {
  revisePlaylistEverywhere(cache, playlistId, (p) => ({
    ...p,
    track_count: nextCount(p.track_count),
  }));
}

function dropTracksFromDetail(
  cache: EventCache,
  playlistId: PlaylistId,
  removedIds: ReadonlySet<TrackId>,
): void {
  cache.setQueryData<PlaylistDetailResponse>(playlistKeys.detail(playlistId), (prev) => {
    if (!prev) return prev;
    const tracks = prev.tracks.filter((t) => !removedIds.has(t.id));
    return { ...prev, tracks, track_count: tracks.length };
  });
}

function isPlaylistDetail(value: unknown): value is PlaylistDetailResponse {
  return isRecord(value) && Array.isArray(value.tracks);
}

export function removeTracksFromPlaylistCache(
  cache: EventCache,
  playlistId: PlaylistId,
  trackIds: readonly TrackId[],
): void {
  const removedIds = new Set(trackIds);
  if (removedIds.size === 0) return;
  const cached = cache.getQueryData(playlistKeys.detail(playlistId));
  const before = isPlaylistDetail(cached) ? cached : undefined;
  dropTracksFromDetail(cache, playlistId, removedIds);
  if (!before) {
    reviseTrackCountEverywhere(cache, playlistId, (count) => Math.max(0, count - removedIds.size));
    return;
  }
  const remainingCount = before.tracks.filter((t) => !removedIds.has(t.id)).length;
  if (remainingCount < before.tracks.length) {
    reviseTrackCountEverywhere(cache, playlistId, () => remainingCount);
  }
}

export function removeTrackFromPlaylistCache(
  cache: EventCache,
  playlistId: PlaylistId,
  trackId: TrackId,
): void {
  removeTracksFromPlaylistCache(cache, playlistId, [trackId]);
}

export function reorderPlaylistCache(
  cache: EventCache,
  playlistId: PlaylistId,
  trackIds: readonly TrackId[],
): void {
  cache.setQueryData<PlaylistDetailResponse>(playlistKeys.detail(playlistId), (prev) => {
    if (!prev) return prev;
    const byId = new Map<TrackId, TrackResponse>(prev.tracks.map((t) => [t.id, t]));
    const namedIds = new Set(trackIds);
    const ordered = [...namedIds]
      .map((id) => byId.get(id))
      .filter((t): t is TrackResponse => t != null);
    const unnamed = prev.tracks.filter((t) => !namedIds.has(t.id));
    return { ...prev, tracks: [...ordered, ...unnamed] };
  });
}
