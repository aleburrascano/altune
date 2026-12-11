import { favoriteRefOf, isFavorite } from '@features/search/core/favorites';
import type { FavoriteEntry, Hit } from '@features/search/core/hit';
import { favoritesOptions, searchKeys } from '@features/search/core/queries';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import { failureReason } from '@shared/ui';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

const NO_ENTRIES: readonly FavoriteEntry[] = [];
const NO_KEYS: readonly string[] = [];

interface FavoriteChange {
  readonly hit: Hit;
  readonly wanted: 'add' | 'remove';
}

export interface FavoritesControl {
  isFavorite: (hit: Hit) => boolean;
  isBusy: (hit: Hit) => boolean;
  toggle: (hit: Hit) => void;
  failure: string | null;
}

function entryOf(hit: Hit): FavoriteEntry {
  return {
    key: hit.favoriteKey,
    kind: hit.kind,
    title: hit.title,
    subtitle: hit.subtitle,
    imageUrl: hit.imageUrl,
  };
}

function applyChange(
  entries: readonly FavoriteEntry[],
  { hit, wanted }: FavoriteChange,
): readonly FavoriteEntry[] {
  const others = entries.filter((entry) => entry.key !== hit.favoriteKey);
  return wanted === 'add' ? [...others, entryOf(hit)] : others;
}

export function useFavorites(): FavoritesControl {
  const { favorites } = useSearchPorts();
  const client = useQueryClient();
  const list = useQuery(favoritesOptions(favorites));
  const [busy, setBusy] = useState(NO_KEYS);
  const listKey = favoritesOptions(favorites).queryKey;

  const change = useMutation({
    mutationFn: ({ hit, wanted }: FavoriteChange) =>
      wanted === 'add' ? favorites.add(favoriteRefOf(hit)) : favorites.remove(favoriteRefOf(hit)),
    onMutate: async (request) => {
      setBusy((keys) => [...keys, request.hit.favoriteKey]);
      await client.cancelQueries({ queryKey: searchKeys.favorites });
      const before = client.getQueryData(listKey);
      client.setQueryData(listKey, applyChange(before ?? NO_ENTRIES, request));
      return { before };
    },
    onError: (error, _request, context) => {
      warn('[search] favourite change failed', error);
      client.setQueryData(listKey, context?.before);
    },
    onSettled: async (_reply, _error, request) => {
      setBusy((keys) => keys.filter((key) => key !== request.hit.favoriteKey));
      await client.invalidateQueries({ queryKey: searchKeys.favorites });
    },
  });

  const entries = list.data;
  return {
    isFavorite: (hit) => entries !== undefined && isFavorite(entries, hit),
    isBusy: (hit) => busy.includes(hit.favoriteKey),
    toggle: (hit) => {
      if (entries === undefined || hit.favoriteKey === '') return;
      change.mutate({ hit, wanted: isFavorite(entries, hit) ? 'remove' : 'add' });
    },
    failure: change.isError
      ? strings.search.favorite.failed({ reason: failureReason(failureKindOf(change.error)) })
      : null,
  };
}
