import { DISCOVERY_KINDS, asFavoriteKey } from '@shared/catalog';
import { ContractError } from '@shared/failure';
import {
  emptyKeyReporter,
  type EmptyKeyReporter,
} from '@shared/apiClient/adapters/emptyFavoriteKey';
import { signalInit, type ApiClient } from '@shared/apiClient/adapters/http';
import {
  asRecord,
  asString,
  conformsTo,
  parseListEnvelope,
} from '@shared/apiClient/core/wireDecoders';
import type { components } from '@shared/apiClient/core/wire.generated';
import type { DiscoveryKind, FavoriteKey } from '@shared/catalog';

const asWireFavorite =
  conformsTo<Pick<components['schemas']['FavoriteDTO'], 'kind' | 'key' | 'title'>>();
type FavoriteRequestWire = components['schemas']['FavoriteRequest'];
const asWireFavoriteRequest =
  conformsTo<{
    [K in keyof FavoriteRequestWire]: FavoriteRequestWire[K] | undefined;
  }>();

export interface Favorite {
  kind: DiscoveryKind;
  key: FavoriteKey;
  title: string;
  subtitle?: string | undefined;
  image_url?: string | undefined;
}

export interface FavoritesResponse {
  items: readonly Favorite[];
  total: number;
}

export interface FavoriteRef {
  kind: DiscoveryKind;
  title: string;
  subtitle: string;
  image_url?: string | undefined;
}

export type FavoriteTarget = FavoriteRef & { favorite_key: FavoriteKey };

interface SubtitleField {
  subtitle?: string;
}

interface ImageUrlField {
  image_url?: string;
}

function optionalSubtitle(r: Record<string, unknown>, at: string): SubtitleField {
  if (r.subtitle == null) return {};
  return { subtitle: asString(r.subtitle, `${at}.subtitle`) };
}

function optionalImageUrl(r: Record<string, unknown>, at: string): ImageUrlField {
  if (r.image_url == null) return {};
  return { image_url: asString(r.image_url, `${at}.image_url`) };
}

function parseFavorite(
  value: unknown,
  at = 'Favorite',
  reportEmptyKey: EmptyKeyReporter = emptyKeyReporter(),
): Favorite | null {
  const r = asRecord(value, at);
  const key = asString(r.key, `${at}.key`);
  if (key === '') {
    reportEmptyKey(`${at}.key`);
    return null;
  }
  const kindText = asString(r.kind, `${at}.kind`);
  const kind = DISCOVERY_KINDS.find((candidate) => candidate === kindText);
  if (kind === undefined) return null;
  return {
    ...asWireFavorite({
      kind,
      key,
      title: asString(r.title, `${at}.title`),
    }),
    key: asFavoriteKey(key),
    ...optionalSubtitle(r, at),
    ...optionalImageUrl(r, at),
  };
}

function parseAddedFavorite(value: unknown): Favorite {
  const favorite = parseFavorite(value, 'Favorite', () => undefined);
  if (favorite === null) throw new ContractError('Favorite', 'the server returned an empty key');
  return favorite;
}

function parseFavoritesResponse(value: unknown, at = 'FavoritesResponse'): FavoritesResponse {
  const r = asRecord(value, at);
  const reportEmptyKey = emptyKeyReporter();
  const { items, total } = parseListEnvelope(r, at, (item, itemAt) =>
    parseFavorite(item, itemAt, reportEmptyKey),
  );
  return { items: items.filter((item) => item !== null), total };
}

export function createFavoritesApi({ apiFetch, apiSend }: Pick<ApiClient, 'apiFetch' | 'apiSend'>) {
  async function listFavorites(signal?: AbortSignal): Promise<FavoritesResponse> {
    return parseFavoritesResponse(await apiFetch('/v1/discovery/favorites', signalInit(signal)));
  }

  async function addFavorite(ref: FavoriteRef): Promise<Favorite> {
    return parseAddedFavorite(
      await apiSend('/v1/discovery/favorites', 'PUT', asWireFavoriteRequest(ref)),
    );
  }

  async function removeFavorite(ref: FavoriteRef): Promise<void> {
    await apiSend('/v1/discovery/favorites', 'DELETE', asWireFavoriteRequest(ref));
  }

  return { listFavorites, addFavorite, removeFavorite };
}
