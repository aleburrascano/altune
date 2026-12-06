import type { FavoriteEntry, FavoriteRef, Hit } from '@features/search/core/hit';

export function favoriteRefOf(hit: Hit): FavoriteRef {
  return {
    kind: hit.kind,
    title: hit.title,
    subtitle: hit.subtitle,
    imageUrl: hit.imageUrl,
  };
}

export function isFavorite(favorites: readonly FavoriteEntry[], hit: Hit): boolean {
  return hit.favoriteKey !== '' && favorites.some((entry) => entry.key === hit.favoriteKey);
}

export function addFavoriteLabel(title: string): string {
  return `Add ${title} to favourites`;
}

export function removeFavoriteLabel(title: string): string {
  return `Remove ${title} from favourites`;
}
