import type { DiscoveryKind } from '@shared/catalog';
import type { WireSchemas } from '@shared/wire';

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

export interface LibraryAlbumsQuery {
  artist_key?: string;
  sort?: 'recent' | 'az' | 'year';
  limit?: number;
  offset?: number;
}

export interface LibraryAlbumsPage {
  items: readonly LibraryAlbum[];
  total: number;
}
