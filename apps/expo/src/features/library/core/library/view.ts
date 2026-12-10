import { asyncView, type AsyncView } from '@shared/ui';
import type { LibrarySort } from '@features/library/core/library/groups';

export type LibraryChip = 'playlists' | 'tracks' | 'albums' | 'artists';

export type SortKey = LibrarySort;

export const ALBUM_SORT_OPTIONS: { key: SortKey; label: string }[] = [
  { key: 'recent', label: 'Recent' },
  { key: 'az', label: 'A–Z' },
  { key: 'year', label: 'Year' },
];

export const ARTIST_SORT_OPTIONS: { key: SortKey; label: string }[] = [
  { key: 'recent', label: 'Recent' },
  { key: 'az', label: 'A–Z' },
];

export const TRACK_SORT_OPTIONS: { key: SortKey; label: string }[] = [
  { key: 'recent', label: 'Recent' },
  { key: 'az', label: 'A–Z' },
  { key: 'year', label: 'Year' },
];

export type PlaylistSort = 'recent' | 'az';

export function playlistSortOf(key: SortKey): PlaylistSort {
  return key === 'az' ? 'az' : 'recent';
}

export const PLAYLIST_SORT_OPTIONS: { key: SortKey; label: string }[] = [
  { key: 'recent', label: 'Recent' },
  { key: 'az', label: 'A–Z' },
];

export interface ListRefresh {
  onRefresh: () => void;
  refreshing: boolean;
}

export interface ListPaging {
  onEndReached: () => void;
  isFetchingNextPage: boolean;
  nextPageFailed: boolean;
  onRetryNextPage: () => void;
}

interface LibrarySectionInput {
  isLoading: boolean;
  error: unknown;
  count: number;
  showEmpty: boolean;
}

export function librarySection(input: LibrarySectionInput): AsyncView {
  const { isLoading, error, count, showEmpty } = input;
  return asyncView({ isLoading, isError: Boolean(error), isEmpty: count === 0 && showEmpty });
}
