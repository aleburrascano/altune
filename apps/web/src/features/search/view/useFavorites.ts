import {
  applyFavoriteChange,
  type FavoriteChange,
  favoriteEntryOf,
  favoriteRefOfEntry,
  isFavorite,
} from '@features/search/core/favorites';
import type { FavoriteEntry, FavoriteList, Hit } from '@features/search/core/hit';
import { favoritesOptions, searchKeys } from '@features/search/core/queries';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import type { FailedAction } from '@features/search/view/useFailedActions';
import { useFailedActions } from '@features/search/view/useFailedActions';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import { failureReason } from '@shared/ui';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

const NO_KEYS: readonly string[] = [];

export interface FavoritesControl {
  isFavorite: (hit: Hit) => boolean;
  isBusy: (hit: Hit) => boolean;
  toggle: (hit: Hit) => void;
  failed: readonly FailedAction[];
}

export interface FavoritesList {
  list: FavoriteList | undefined;
  loading: boolean;
  loadError: unknown;
  reload: () => void;
  isRemoving: (entry: FavoriteEntry) => boolean;
  remove: (entry: FavoriteEntry) => void;
  failed: readonly FailedAction[];
}

type FailureWords = (change: FavoriteChange, error: unknown) => string;

function undone(change: FavoriteChange): FavoriteChange {
  return { entry: change.entry, wanted: change.wanted === 'add' ? 'remove' : 'add' };
}

function useFavoriteChanges(wordsOf: FailureWords) {
  const { favorites } = useSearchPorts();
  const client = useQueryClient();
  const listKey = favoritesOptions(favorites).queryKey;
  const [busy, setBusy] = useState(NO_KEYS);
  const failures = useFailedActions();

  function applyToList(change: FavoriteChange): void {
    client.setQueryData(listKey, (list) =>
      list === undefined ? list : applyFavoriteChange(list, change),
    );
  }

  const change = useMutation({
    mutationFn: ({ entry, wanted }: FavoriteChange) =>
      wanted === 'add'
        ? favorites.add(favoriteRefOfEntry(entry))
        : favorites.remove(favoriteRefOfEntry(entry)),
    onMutate: async (request) => {
      setBusy((keys) => [...keys, request.entry.key]);
      failures.forget(request.entry.key);
      await client.cancelQueries({ queryKey: searchKeys.favorites });
      applyToList(request);
    },
    onError: (error, request) => {
      warn('[search] favourite change failed', error);
      applyToList(undone(request));
      failures.remember(request.entry.key, wordsOf(request, error));
    },
    onSettled: async (_reply, _error, request) => {
      setBusy((keys) => keys.filter((key) => key !== request.entry.key));
      await client.invalidateQueries({ queryKey: searchKeys.favorites });
    },
  });
  return { change, busy, failed: failures.failed };
}

function reasonOf(error: unknown): string {
  return failureReason(failureKindOf(error));
}

function toggleFailureText({ entry, wanted }: FavoriteChange, error: unknown): string {
  const words =
    wanted === 'add' ? strings.search.favorite.item.failed : strings.search.favorite.remove.failed;
  return words({ title: entry.title, reason: reasonOf(error) });
}

function removeFailureText({ entry }: FavoriteChange, error: unknown): string {
  return strings.favorites.remove.item.failed({ title: entry.title, reason: reasonOf(error) });
}

export function useFavorites(): FavoritesControl {
  const { favorites } = useSearchPorts();
  const list = useQuery(favoritesOptions(favorites));
  const { change, busy, failed } = useFavoriteChanges(toggleFailureText);

  const entries = list.data?.items;
  return {
    isFavorite: (hit) => entries !== undefined && isFavorite(entries, hit),
    isBusy: (hit) => busy.includes(hit.favoriteKey),
    toggle: (hit) => {
      if (entries === undefined || hit.favoriteKey === '') return;
      change.mutate({
        entry: favoriteEntryOf(hit),
        wanted: isFavorite(entries, hit) ? 'remove' : 'add',
      });
    },
    failed,
  };
}

export function useFavoritesList(): FavoritesList {
  const { favorites } = useSearchPorts();
  const list = useQuery(favoritesOptions(favorites));
  const { change, busy, failed } = useFavoriteChanges(removeFailureText);
  return {
    list: list.data,
    loading: list.isPending,
    loadError: list.isError ? list.error : null,
    reload: () => {
      void list.refetch();
    },
    isRemoving: (entry) => busy.includes(entry.key),
    remove: (entry) => {
      change.mutate({ entry, wanted: 'remove' });
    },
    failed,
  };
}
