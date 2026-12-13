import { playlistEventOf } from '@features/library/adapters/http/playlistFrame';
import {
  detailRenamed,
  detailReordered,
  detailWithout,
  holds,
  isComplete,
  listFollowsName,
  summaryOf,
  withName,
  withoutPlaylist,
  withSummary,
} from '@features/library/core/cachedLists';
import type { PlaylistEvent, PlaylistFrame } from '@features/library/core/liveEvents';
import type { PlaylistListArgs } from '@features/library/core/queries';
import { libraryKeys, playlistListArgsOf, playlistOptions } from '@features/library/core/queries';
import type { PlaylistDetail, PlaylistPage } from '@features/library/core/types';
import type { PlaylistsPort } from '@features/library/ports/libraryPorts';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import type { InfiniteData, QueryClient } from '@tanstack/react-query';

export interface PlaylistEventsDeps {
  readonly queries: QueryClient;
  readonly playlists: PlaylistsPort;
}

export interface PlaylistEvents {
  handle(frame: PlaylistFrame): boolean;
}

interface ListRef {
  readonly key: readonly unknown[];
  readonly args: PlaylistListArgs;
  readonly pages: readonly PlaylistPage[];
  readonly write: (pages: readonly PlaylistPage[]) => void;
}

function keepingStale(queries: QueryClient, key: readonly unknown[], set: () => void): void {
  const wasStale = queries.getQueryState(key)?.isInvalidated === true;
  set();
  if (wasStale) void queries.invalidateQueries({ queryKey: key, exact: true });
}

function listsOf(queries: QueryClient): readonly ListRef[] {
  const refs: ListRef[] = [];
  const cached = queries.getQueriesData<InfiniteData<PlaylistPage>>({
    queryKey: libraryKeys.playlistLists,
  });
  for (const [key, data] of cached) {
    const args = playlistListArgsOf(key);
    if (data === undefined || args === null) continue;
    refs.push({
      key,
      args,
      pages: data.pages,
      write: (pages) => {
        keepingStale(queries, key, () => {
          queries.setQueryData<InfiniteData<PlaylistPage>>(key, { ...data, pages: [...pages] });
        });
      },
    });
  }
  const sheet = queries.getQueryData<PlaylistPage>(libraryKeys.sheetPlaylists);
  if (sheet !== undefined) {
    refs.push({
      key: libraryKeys.sheetPlaylists,
      args: { q: '', sort: 'recent' },
      pages: [sheet],
      write: ([first]) => {
        if (first === undefined) return;
        keepingStale(queries, libraryKeys.sheetPlaylists, () => {
          queries.setQueryData<PlaylistPage>(libraryKeys.sheetPlaylists, first);
        });
      },
    });
  }
  return refs;
}

export function createPlaylistEvents({ queries, playlists }: PlaylistEventsDeps): PlaylistEvents {
  const running = new Set<string>();
  const again = new Set<string>();

  function invalidate(key: readonly unknown[]): void {
    void queries.invalidateQueries({ queryKey: key, exact: true });
  }

  function patchDetail(playlistId: string, change: (detail: PlaylistDetail) => PlaylistDetail) {
    const detail = queries.getQueryData<PlaylistDetail>(libraryKeys.playlist(playlistId));
    if (detail === undefined) return;
    const next = change(detail);
    if (next !== detail)
      queries.setQueryData<PlaylistDetail>(libraryKeys.playlist(playlistId), next);
  }

  function isCached(playlistId: string): boolean {
    return (
      queries.getQueryData(libraryKeys.playlist(playlistId)) !== undefined ||
      listsOf(queries).some((list) => holds(list.pages, playlistId) !== null)
    );
  }

  function alreadyHolds(playlistId: string, trackIds: readonly string[]): boolean {
    const detail = queries.getQueryData<PlaylistDetail>(libraryKeys.playlist(playlistId));
    if (detail === undefined) return false;
    return trackIds.every((id) => detail.tracks.some((track) => track.id === id));
  }

  function needsReadBack(event: PlaylistEvent): boolean {
    switch (event.kind) {
      case 'created':
      case 'deleted':
        return false;
      case 'added':
        return !alreadyHolds(event.playlistId, event.trackIds);
      case 'renamed':
      case 'reordered':
      case 'removed':
        return true;
    }
  }

  function forget(playlistId: string): void {
    for (const list of listsOf(queries)) {
      if (holds(list.pages, playlistId) !== null)
        list.write(withoutPlaylist(list.pages, playlistId));
      else if (!isComplete(list.pages)) invalidate(list.key);
    }
    queries.removeQueries({ queryKey: libraryKeys.playlist(playlistId), exact: true });
  }

  function created(playlistId: string, name: string): void {
    for (const list of listsOf(queries)) {
      if (holds(list.pages, playlistId) !== null)
        list.write(withName(list.pages, playlistId, name));
      else invalidate(list.key);
    }
  }

  function renamed(playlistId: string, name: string): void {
    patchDetail(playlistId, (detail) => detailRenamed(detail, name));
    for (const list of listsOf(queries)) {
      const { q, sort } = list.args;
      const held = holds(list.pages, playlistId);
      if (held === null) {
        if (q !== '' || (sort === 'az' && !isComplete(list.pages))) invalidate(list.key);
      } else if (held.name !== name) {
        list.write(withName(list.pages, playlistId, name));
        if (listFollowsName(q, sort)) invalidate(list.key);
      }
    }
  }

  function applyInPlace(event: PlaylistEvent): void {
    switch (event.kind) {
      case 'created':
        created(event.playlistId, event.name);
        return;
      case 'deleted':
        forget(event.playlistId);
        return;
      case 'renamed':
        renamed(event.playlistId, event.name);
        return;
      case 'reordered':
        patchDetail(event.playlistId, (detail) => detailReordered(detail, event.trackIds));
        return;
      case 'removed':
        patchDetail(event.playlistId, (detail) => detailWithout(detail, event.trackIds));
        return;
      case 'added':
        return;
    }
  }

  async function reconcileOnce(playlistId: string): Promise<void> {
    try {
      await queries.cancelQueries({ queryKey: libraryKeys.playlist(playlistId), exact: true });
      const detail = await queries.fetchQuery({
        ...playlistOptions(playlists, playlistId),
        staleTime: 0,
      });
      for (const list of listsOf(queries)) {
        if (holds(list.pages, playlistId) !== null) {
          list.write(withSummary(list.pages, summaryOf(detail)));
        }
      }
    } catch (error) {
      if (failureKindOf(error) === 'not-found') {
        forget(playlistId);
        return;
      }
      warn('[library] reading a changed playlist failed', error);
      invalidate(libraryKeys.playlist(playlistId));
      for (const list of listsOf(queries)) {
        if (holds(list.pages, playlistId) !== null) invalidate(list.key);
      }
    }
  }

  async function reconcile(playlistId: string): Promise<void> {
    if (running.has(playlistId)) {
      again.add(playlistId);
      return;
    }
    running.add(playlistId);
    try {
      do {
        again.delete(playlistId);
        await reconcileOnce(playlistId);
      } while (again.has(playlistId));
    } finally {
      running.delete(playlistId);
    }
  }

  return {
    handle: (frame) => {
      const event = playlistEventOf(frame);
      if (event === null) return false;
      try {
        applyInPlace(event);
        if (needsReadBack(event) && isCached(event.playlistId)) void reconcile(event.playlistId);
        return true;
      } catch (error) {
        warn('[library] applying a playlist event failed', error);
        return false;
      }
    },
  };
}
