import { hitKindOf } from '@features/search/adapters/http/readers';
import type { FavoriteEntry, FavoriteList, FavoriteRef } from '@features/search/core/favorites';
import type { HitSource } from '@features/search/core/hit';
import { KNOWN_PROVIDERS, UNKNOWN_PROVIDER } from '@features/search/core/providers';
import type { FavoritesPort } from '@features/search/ports/searchPorts';
import type { components } from '@generated/wire.generated';
import type { ApiClient, Fields } from '@shared/apiClient';
import { fieldsOf, listOf, numberOf, route, textOf, textOrNull } from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

type Schemas = components['schemas'];

const SENDABLE_PROVIDERS: readonly Schemas['Provider'][] = KNOWN_PROVIDERS;

function favoriteSourceOf(fields: Fields, at: string): HitSource | null {
  const provider = textOrNull(fields.provider, `${at}.provider`);
  const externalId = textOrNull(fields.external_id, `${at}.external_id`);
  if (provider === null || provider === UNKNOWN_PROVIDER) return null;
  return externalId === null || externalId === '' ? null : { provider, externalId };
}

function parseFavorite(value: unknown, at: string): FavoriteEntry {
  const fields = fieldsOf(value, at);
  return {
    key: textOf(fields.key, `${at}.key`),
    kind: hitKindOf(fields.kind),
    title: textOf(fields.title, `${at}.title`),
    subtitle: textOrNull(fields.subtitle, `${at}.subtitle`),
    imageUrl: webUrlOrNull(textOrNull(fields.image_url, `${at}.image_url`)),
    source: favoriteSourceOf(fields, at),
  };
}

function parseFavorites(value: unknown): FavoriteList {
  const fields = fieldsOf(value, 'favorites');
  const items = listOf(fields.items, 'favorites.items', parseFavorite).filter(
    (entry) => entry.key !== '',
  );
  return { items, total: numberOf(fields.total, 'favorites.total') };
}

function favoriteSourceBody(source: HitSource | null): Schemas['FavoriteRequest'] {
  const provider = SENDABLE_PROVIDERS.find((known) => known === source?.provider);
  if (source === null || provider === undefined || source.externalId === '') return {};
  return { provider, external_id: source.externalId };
}

function favoriteBody(ref: FavoriteRef): Schemas['FavoriteRequest'] {
  const body: Schemas['FavoriteRequest'] = {
    kind: ref.kind,
    title: ref.title,
    subtitle: ref.subtitle ?? '',
    ...favoriteSourceBody(ref.source),
  };
  return ref.imageUrl === null ? body : { ...body, image_url: ref.imageUrl };
}

export function createHttpFavoritesPort(client: ApiClient): FavoritesPort {
  return {
    list: async (signal) =>
      parseFavorites(await client.get(route('/v1/discovery/favorites'), {}, signal)),
    add: async (ref) => {
      await client.send('PUT', route('/v1/discovery/favorites'), favoriteBody(ref));
    },
    remove: async (ref) => {
      await client.send('DELETE', route('/v1/discovery/favorites'), favoriteBody(ref));
    },
  };
}
