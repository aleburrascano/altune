import { getPreviewUrl } from '@shared/catalog';
import type { DiscoveryKind, DiscoveryResult, FavoriteKey } from '@shared/catalog';
import { resultKey, resultSecondaryLine } from '@features/search/core/resultDisplay';

export interface FavoriteModel {
  kind: DiscoveryKind;
  favoriteKey: FavoriteKey;
  title: string;
  subtitle: string;
  imageUrl: string | undefined;
}

export interface ResultRowModel {
  key: string;
  kind: DiscoveryKind;
  title: string;
  subtitle: string | null;
  imageUrl: string | null;
  secondaryLine: string;
  favorite: FavoriteModel | null;
  previewUrl: string | null;
  onPress: () => void;
}

export type ResultTap = (tapped: DiscoveryResult, position: number) => void;

function favoriteOf(picked: DiscoveryResult): FavoriteModel | null {
  if (picked.favorite_key == null) return null;
  return {
    kind: picked.kind,
    favoriteKey: picked.favorite_key,
    title: picked.title,
    subtitle: picked.subtitle ?? '',
    imageUrl: picked.image_url ?? undefined,
  };
}

function previewUrlOf(picked: DiscoveryResult): string | null {
  return picked.kind === 'track' ? getPreviewUrl(picked.extras) : null;
}

export function toResultRowModel(
  picked: DiscoveryResult,
  position: number,
  onTap: ResultTap,
): ResultRowModel {
  return {
    key: resultKey(picked, position),
    kind: picked.kind,
    title: picked.title,
    subtitle: picked.subtitle,
    imageUrl: picked.image_url ?? null,
    secondaryLine: resultSecondaryLine(picked),
    favorite: favoriteOf(picked),
    previewUrl: previewUrlOf(picked),
    onPress: () => onTap(picked, position),
  };
}

export function toResultRowModels(
  picked: readonly DiscoveryResult[],
  onTap: ResultTap,
): ResultRowModel[] {
  return picked.map((item, position) => toResultRowModel(item, position, onTap));
}
