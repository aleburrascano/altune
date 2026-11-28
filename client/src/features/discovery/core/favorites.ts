import type { DiscoveryKind, FavoriteKey } from '@shared/catalog';

type Shown = {
  title: string;
  image_url?: string | undefined;
};

export type FavoriteRef = Shown & {
  kind: DiscoveryKind;
  subtitle: string;
};

export type FavoriteTarget = FavoriteRef & { favorite_key: FavoriteKey };

export type Favorite = Shown & {
  kind: DiscoveryKind;
  key: FavoriteKey;
  subtitle?: string | undefined;
};

export type FavoritesResponse = { total: number; items: Favorite[] };
