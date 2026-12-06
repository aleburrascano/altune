import type {
  DiscoveryKind,
  DiscoveryProviderStatus,
  DiscoveryResult,
  DiscoverySource,
} from '@shared/catalog';

export interface ContentFetchResponse {
  items: readonly DiscoveryResult[];
  provider_name: string;
  status: DiscoveryProviderStatus;
}

export interface ArtistContentResponse {
  top_tracks: ContentFetchResponse;
  albums: ContentFetchResponse;
}

export interface ArtistContentOptions {
  tracksLimit?: number;
  albumsLimit?: number;
  knownIds?: readonly DiscoverySource[];
}

export type { AlbumTracksRequest, EnrichmentResponse } from '@shared/apiClient';

export interface DeezerEnrichmentResponse {
  has_content: boolean;
  bpm: number;
  gain: number;
  explicit: boolean;
  label: string;
  genres: readonly string[];
  upc: string;
  record_type: string;
  featured_artists?: readonly unknown[];
}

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

export interface LibraryAlbum {
  identity_key: string;
  album: string;
  artist: string;
  artwork_url: string | null;
  year: number | null;
  track_count: number;
}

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
