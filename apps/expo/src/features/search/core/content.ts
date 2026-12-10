import type { DiscoveryKind } from '@shared/catalog';
import type { Override, WireQuery, WireSchemas } from '@shared/wire';

export type {
  AlbumTracksRequest,
  ArtistContentOptions,
  ArtistContentResponse,
  ContentFetchResponse,
  DeezerEnrichmentResponse,
  EnrichmentResponse,
} from '@shared/apiClient';

export interface EnrichmentLookup {
  kind: DiscoveryKind;
  title?: string | undefined;
  subtitle?: string | null | undefined;
  mbid?: string | undefined;
  signal?: AbortSignal | undefined;
}

export interface DeezerLookup {
  kind: DiscoveryKind;
  title: string;
  subtitle?: string | null | undefined;
  signal?: AbortSignal | undefined;
}

export type LibraryAlbum = Pick<
  WireSchemas['AlbumGroupDTO'],
  'identity_key' | 'album' | 'artist' | 'artwork_url' | 'year' | 'track_count'
>;

export type LibraryAlbumsQuery = Override<
  Pick<WireQuery<'/v1/library/albums', 'get'>, 'artist_key' | 'sort' | 'limit' | 'offset'>,
  'sort',
  'recent' | 'az' | 'year'
>;

export interface LibraryAlbumsPage {
  items: readonly LibraryAlbum[];
  total: number;
}
