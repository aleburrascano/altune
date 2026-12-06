import {
  setQueryParam,
  signalInit,
  withQuery,
  type ApiClient,
} from '@shared/apiClient/adapters/http';
import { clampLimit } from '@shared/apiClient/core/endpointLimits';
import type { components } from '@shared/apiClient/core/wire.generated';
import {
  parseListEnvelope,
  asNumber,
  asRecord,
  asString,
  nullableNumber,
  nullableString,
} from '@shared/apiClient/core/wireDecoders';

export type LibrarySort = 'recent' | 'az' | 'year';

export interface LibraryQuery {
  q?: string;
  artist_key?: string;
  sort?: LibrarySort;
  limit?: number;
  offset?: number;
}

type Schemas = components['schemas'];

type AlbumGroup = Schemas['AlbumGroupDTO'];

type ArtistGroup = Schemas['ArtistGroupDTO'];

export type ListAlbumsResponse = Schemas['ListAlbumsResponse'];

export type ListArtistsResponse = Schemas['ListArtistsResponse'];

function parseAlbumGroup(value: unknown, at: string): AlbumGroup {
  const r = asRecord(value, at);
  return {
    key: asString(r.key, `${at}.key`),
    identity_key: asString(r.identity_key, `${at}.identity_key`),
    album: asString(r.album, `${at}.album`),
    artist: asString(r.artist, `${at}.artist`),
    artwork_url: nullableString(r.artwork_url, `${at}.artwork_url`),
    year: nullableNumber(r.year, `${at}.year`),
    track_count: asNumber(r.track_count, `${at}.track_count`),
    most_recent_added_at: asString(r.most_recent_added_at, `${at}.most_recent_added_at`),
  };
}

function parseArtistGroup(value: unknown, at: string): ArtistGroup {
  const r = asRecord(value, at);
  return {
    key: asString(r.key, `${at}.key`),
    identity_key: asString(r.identity_key, `${at}.identity_key`),
    artist: asString(r.artist, `${at}.artist`),
    artwork_url: nullableString(r.artwork_url, `${at}.artwork_url`),
    track_count: asNumber(r.track_count, `${at}.track_count`),
    most_recent_added_at: asString(r.most_recent_added_at, `${at}.most_recent_added_at`),
  };
}

function parseListAlbumsResponse(value: unknown, at = 'ListAlbumsResponse'): ListAlbumsResponse {
  const r = asRecord(value, at);
  return parseListEnvelope(r, at, parseAlbumGroup);
}

function parseListArtistsResponse(value: unknown, at = 'ListArtistsResponse'): ListArtistsResponse {
  const r = asRecord(value, at);
  return parseListEnvelope(r, at, parseArtistGroup);
}

function libraryParams(query: LibraryQuery): URLSearchParams {
  const params = new URLSearchParams();
  setQueryParam(params, 'q', query.q);
  setQueryParam(params, 'artist_key', query.artist_key);
  if (query.sort) params.set('sort', query.sort);
  if (query.limit !== undefined)
    params.set('limit', String(clampLimit('library_page', query.limit)));
  if (query.offset !== undefined) params.set('offset', String(query.offset));
  return params;
}

export function createLibraryApi({ apiFetch }: Pick<ApiClient, 'apiFetch'>) {
  async function getLibraryAlbums(
    query: LibraryQuery = {},
    signal?: AbortSignal,
  ): Promise<ListAlbumsResponse> {
    return parseListAlbumsResponse(
      await apiFetch(withQuery('/v1/library/albums', libraryParams(query)), signalInit(signal)),
    );
  }

  async function getLibraryArtists(
    query: LibraryQuery = {},
    signal?: AbortSignal,
  ): Promise<ListArtistsResponse> {
    return parseListArtistsResponse(
      await apiFetch(withQuery('/v1/library/artists', libraryParams(query)), signalInit(signal)),
    );
  }

  return { getLibraryAlbums, getLibraryArtists };
}
