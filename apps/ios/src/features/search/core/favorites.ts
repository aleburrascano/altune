import type { FavoriteTarget } from '@shared/apiClient';
import type { FavoriteModel } from '@features/search/core/resultRow';

export type { Favorite, FavoriteRef, FavoriteTarget, FavoritesResponse } from '@shared/apiClient';

export function toFavoriteTarget(model: FavoriteModel): FavoriteTarget {
  return {
    kind: model.kind,
    favorite_key: model.favoriteKey,
    title: model.title,
    subtitle: model.subtitle,
    image_url: model.imageUrl,
  };
}
