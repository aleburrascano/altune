import { featuringKey } from '@features/library/core/featuring';
import type { LibrarySort } from '@features/library/core/libraryView';
import type { FeaturedArtist, LibraryTrack, TrackPage } from '@features/library/core/types';
import type {
  LibraryPort,
  PageRequest,
  PlaylistsPort,
  TrackScope,
} from '@features/library/ports/libraryPorts';
import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query';

const PAGE_SIZE = 50;
const SHEET_PLAYLIST_LIMIT = 200;
const ACQUISITION_POLL_MS = 5_000;

export const libraryKeys = {
  all: ['library'],
  tracks: (scope: TrackScope, q: string, sort: LibrarySort | null) => [
    'library',
    'tracks',
    scope,
    q,
    sort,
  ],
  albums: (q: string, sort: LibrarySort | null, artistKey: string | null) => [
    'library',
    'albums',
    q,
    sort,
    artistKey,
  ],
  artists: (q: string, sort: LibrarySort) => ['library', 'artists', q, sort],
  featuring: (key: string) => ['library', 'featuring', key],
  facts: (trackId: string) => ['library', 'facts', trackId],
  playlistLists: ['library', 'playlists', 'list'],
  playlists: (q: string, sort: 'recent' | 'az') => ['library', 'playlists', 'list', q, sort],
  sheetPlaylists: ['library', 'playlists', 'sheet'],
  playlist: (playlistId: string) => ['library', 'playlists', 'detail', playlistId],
} as const;

export interface PlaylistListArgs {
  readonly q: string;
  readonly sort: 'recent' | 'az';
}

export function playlistListArgsOf(key: readonly unknown[]): PlaylistListArgs | null {
  const [, , , q, sort] = key;
  if (typeof q !== 'string') return null;
  if (sort !== 'recent' && sort !== 'az') return null;
  return { q, sort };
}

interface Paging {
  readonly offset: number;
}

interface GroupLike {
  readonly items: readonly unknown[];
  readonly total: number;
}

const FIRST_PAGE: Paging = { offset: 0 };

function nextGroupPage(last: GroupLike, pages: readonly GroupLike[]): Paging | undefined {
  const loaded = pages.reduce((count, page) => count + page.items.length, 0);
  return last.items.length > 0 && loaded < last.total ? { offset: loaded } : undefined;
}

interface Paged<Item> {
  readonly pages: readonly { readonly items: readonly Item[] }[];
}

const NO_ITEMS: readonly never[] = [];

export function loadedItems<Item>(loaded: Paged<Item> | undefined): readonly Item[] {
  return loaded === undefined ? NO_ITEMS : loaded.pages.flatMap((page) => page.items);
}

function anyDownloading(tracks: readonly LibraryTrack[]): boolean {
  return tracks.some((track) => track.status === 'pending');
}

function pollWhileDownloading(pages: readonly TrackPage[] | undefined): number | false {
  if (pages === undefined) return false;
  return anyDownloading(pages.flatMap((page) => page.items)) ? ACQUISITION_POLL_MS : false;
}

function pageRequest(q: string, sort: LibrarySort | null, paging: Paging): PageRequest {
  return { q, sort, offset: paging.offset, limit: PAGE_SIZE };
}

export function tracksOptions(
  port: LibraryPort,
  scope: TrackScope,
  q: string,
  sort: LibrarySort | null,
) {
  return infiniteQueryOptions({
    queryKey: libraryKeys.tracks(scope, q, sort),
    queryFn: ({ pageParam, signal }) =>
      port.tracks({ ...pageRequest(q, sort, pageParam), scope }, signal),
    initialPageParam: FIRST_PAGE,
    getNextPageParam: (last) =>
      last.hasMore && last.items.length > 0
        ? { offset: last.offset + last.items.length }
        : undefined,
    refetchInterval: (query) => pollWhileDownloading(query.state.data?.pages),
  });
}

export function featuringOptions(port: LibraryPort, artist: FeaturedArtist) {
  return queryOptions({
    queryKey: libraryKeys.featuring(featuringKey(artist)),
    queryFn: ({ signal }) => port.featuring(artist, signal),
    refetchInterval: (query) =>
      query.state.data !== undefined && anyDownloading(query.state.data.items)
        ? ACQUISITION_POLL_MS
        : false,
  });
}

export function trackFactsOptions(port: LibraryPort, trackId: string) {
  return queryOptions({
    queryKey: libraryKeys.facts(trackId),
    queryFn: ({ signal }) => port.facts(trackId, signal),
  });
}

export function albumsOptions(
  port: LibraryPort,
  q: string,
  sort: LibrarySort | null,
  artistKey: string | null = null,
) {
  return infiniteQueryOptions({
    queryKey: libraryKeys.albums(q, sort, artistKey),
    queryFn: ({ pageParam, signal }) =>
      port.albums(
        artistKey === null
          ? pageRequest(q, sort, pageParam)
          : { ...pageRequest(q, sort, pageParam), artistKey },
        signal,
      ),
    initialPageParam: FIRST_PAGE,
    getNextPageParam: nextGroupPage,
  });
}

export function artistsOptions(port: LibraryPort, q: string, sort: LibrarySort) {
  return infiniteQueryOptions({
    queryKey: libraryKeys.artists(q, sort),
    queryFn: ({ pageParam, signal }) => port.artists(pageRequest(q, sort, pageParam), signal),
    initialPageParam: FIRST_PAGE,
    getNextPageParam: nextGroupPage,
  });
}

export function playlistsOptions(port: PlaylistsPort, q: string, sort: 'recent' | 'az') {
  return infiniteQueryOptions({
    queryKey: libraryKeys.playlists(q, sort),
    queryFn: ({ pageParam, signal }) =>
      port.list({ q, sort, offset: pageParam.offset, limit: PAGE_SIZE }, signal),
    initialPageParam: FIRST_PAGE,
    getNextPageParam: nextGroupPage,
  });
}

export function sheetPlaylistsOptions(port: PlaylistsPort) {
  return queryOptions({
    queryKey: libraryKeys.sheetPlaylists,
    queryFn: ({ signal }) =>
      port.list({ q: '', sort: 'recent', offset: 0, limit: SHEET_PLAYLIST_LIMIT }, signal),
  });
}

export function playlistOptions(port: PlaylistsPort, playlistId: string) {
  return queryOptions({
    queryKey: libraryKeys.playlist(playlistId),
    queryFn: ({ signal }) => port.detail(playlistId, signal),
  });
}
