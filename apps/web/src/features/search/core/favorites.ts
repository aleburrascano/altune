import type { Hit, HitKind, HitSource } from '@features/search/core/hit';
import { detailPathOf, recoveryQuery, sourceOf } from '@features/search/core/routes';
import { strings } from '@generated/strings';
import { searchPath } from '@shared/routes';

export type FavoriteKind = HitKind;

export interface FavoriteEntry {
  readonly key: string;
  readonly kind: FavoriteKind;
  readonly title: string;
  readonly subtitle: string | null;
  readonly imageUrl: string | null;
  readonly source: HitSource | null;
}

export interface FavoriteList {
  readonly items: readonly FavoriteEntry[];
  readonly total: number;
}

export interface FavoriteRef {
  readonly kind: FavoriteKind;
  readonly title: string;
  readonly subtitle: string | null;
  readonly imageUrl: string | null;
  readonly source: HitSource | null;
}

function favoriteRefOf(hit: Hit): FavoriteRef {
  return {
    kind: hit.kind,
    title: hit.title,
    subtitle: hit.subtitle,
    imageUrl: hit.imageUrl,
    source: sourceOf(hit),
  };
}

export function favoriteEntryOf(hit: Hit): FavoriteEntry {
  return { ...favoriteRefOf(hit), key: hit.favoriteKey };
}

export function favoriteRefOfEntry(entry: FavoriteEntry): FavoriteRef {
  return {
    kind: entry.kind,
    title: entry.title,
    subtitle: entry.subtitle,
    imageUrl: entry.imageUrl,
    source: entry.source,
  };
}

export function favoriteKeysOf(favorites: readonly FavoriteEntry[]): ReadonlySet<string> {
  return new Set(favorites.map((entry) => entry.key));
}

export function isFavorite(favoriteKeys: ReadonlySet<string>, hit: Hit): boolean {
  return hit.favoriteKey !== '' && favoriteKeys.has(hit.favoriteKey);
}

export function addFavoriteLabel(title: string): string {
  return strings.search.favorite.add.label({ title });
}

export function removeFavoriteLabel(title: string): string {
  return strings.search.favorite.remove.label({ title });
}

export interface FavoriteChange {
  readonly entry: FavoriteEntry;
  readonly wanted: 'add' | 'remove';
}

export function applyFavoriteChange(list: FavoriteList, { entry, wanted }: FavoriteChange) {
  const others = list.items.filter((item) => item.key !== entry.key);
  const present = others.length !== list.items.length;
  if (wanted === 'add') {
    return { items: [entry, ...others], total: present ? list.total : list.total + 1 };
  }
  return { items: others, total: present ? Math.max(0, list.total - 1) : list.total };
}

export function favoriteOpenPath(entry: FavoriteEntry): string {
  return detailPathOf(entry) ?? searchPath(recoveryQuery(entry));
}

export interface FavoriteGroup {
  readonly kind: Exclude<FavoriteKind, 'other'>;
  readonly items: readonly FavoriteEntry[];
}

const GROUP_ORDER: readonly FavoriteGroup['kind'][] = ['artist', 'album', 'track', 'playlist'];

export function groupFavorites(entries: readonly FavoriteEntry[]): readonly FavoriteGroup[] {
  return GROUP_ORDER.map((kind) => ({
    kind,
    items: entries.filter((entry) => entry.kind === kind),
  })).filter((group) => group.items.length > 0);
}

export function favoriteGroupTitle(kind: FavoriteGroup['kind']): string {
  switch (kind) {
    case 'artist':
      return strings.favorites.group.artists.title;
    case 'album':
      return strings.favorites.group.albums.title;
    case 'track':
      return strings.favorites.group.tracks.title;
    case 'playlist':
      return strings.favorites.group.playlists.title;
  }
}
