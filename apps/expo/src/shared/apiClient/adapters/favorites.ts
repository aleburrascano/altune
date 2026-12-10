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
  parseKnownOrFallback,
  parseListEnvelope,
} from '@shared/apiClient/core/wireDecoders';
import type { DiscoveryKind, DiscoveryResult, FavoriteKey } from '@shared/catalog';
import type { Loose, Optional, Override, Present, WireSchemas } from '@shared/wire';

type FavoriteDto = WireSchemas['FavoriteDTO'];

const asWireFavorite = conformsTo<Pick<FavoriteDto, 'kind' | 'key' | 'title'>>();
const asWireFavoriteRequest = conformsTo<Loose<WireSchemas['FavoriteRequest']>>();

export type Favorite = Optional<
  Override<Override<FavoriteDto, 'kind', DiscoveryKind>, 'key', FavoriteKey>,
  'subtitle' | 'image_url'
>;

export type FavoritesResponse = Override<
  WireSchemas['FavoritesResponse'],
  'items',
  readonly Favorite[]
>;

export type FavoriteRef = Optional<
  Override<
    Present<WireSchemas['FavoriteRequest'], 'title' | 'subtitle' | 'kind'>,
    'kind',
    DiscoveryKind
  >,
  'image_url'
>;

export type FavoriteTarget = FavoriteRef &
  Required<Override<Pick<DiscoveryResult, 'favorite_key'>, 'favorite_key', FavoriteKey>>;

function optionalSubtitle(r: Record<string, unknown>, at: string): Pick<Favorite, 'subtitle'> {
  if (r.subtitle == null) return {};
  return { subtitle: asString(r.subtitle, `${at}.subtitle`) };
}

function optionalImageUrl(r: Record<string, unknown>, at: string): Pick<Favorite, 'image_url'> {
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
  const kind = parseKnownOrFallback(asString(r.kind, `${at}.kind`), DISCOVERY_KINDS, null);
  if (kind === null) return null;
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
