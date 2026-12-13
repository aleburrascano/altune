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
  failure: string | null;
}

export interface FavoritesList {
  list: FavoriteList | undefined;
  loading: boolean;
  loadError: unknown;
  reload: () => void;
  isRemoving: (entry: FavoriteEntry) => boolean;
  remove: (entry: FavoriteEntry) => void;
  failure: string | null;
}

function useFavoriteChanges() {
  const { favorites } = useSearchPorts();
  const client = useQueryClient();
  const listKey = favoritesOptions(favorites).queryKey;
  const [busy, setBusy] = useState(NO_KEYS);

  const change = useMutation({
    mutationFn: ({ entry, wanted }: FavoriteChange) =>
      wanted === 'add'
        ? favorites.add(favoriteRefOfEntry(entry))
        : favorites.remove(favoriteRefOfEntry(entry)),
    onMutate: async (request) => {
      setBusy((keys) => [...keys, request.entry.key]);
      await client.cancelQueries({ queryKey: searchKeys.favorites });
      const before = client.getQueryData(listKey);
      if (before !== undefined) client.setQueryData(listKey, applyFavoriteChange(before, request));
      return { before };
    },
    onError: (error, _request, context) => {
      warn('[search] favourite change failed', error);
      client.setQueryData(listKey, context?.before);
    },
    onSettled: async (_reply, _error, request) => {
      setBusy((keys) => keys.filter((key) => key !== request.entry.key));
      await client.invalidateQueries({ queryKey: searchKeys.favorites });
    },
  });
  return { change, busy };
}

export function useFavorites(): FavoritesControl {
  const { favorites } = useSearchPorts();
  const list = useQuery(favoritesOptions(favorites));
  const { change, busy } = useFavoriteChanges();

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
    failure: change.isError
      ? strings.search.favorite.failed({ reason: failureReason(failureKindOf(change.error)) })
      : null,
  };
}

export function useFavoritesList(): FavoritesList {
  const { favorites } = useSearchPorts();
  const list = useQuery(favoritesOptions(favorites));
  const { change, busy } = useFavoriteChanges();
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
    failure: change.isError
      ? strings.favorites.remove.failed({ reason: failureReason(failureKindOf(change.error)) })
      : null,
  };
}
