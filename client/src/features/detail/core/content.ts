import type {
  DiscoveryKind,
  DiscoveryProviderStatus,
  DiscoveryResult,
  DiscoverySource,
} from '@shared/catalog';

export type ContentFetchResponse = {
  items: DiscoveryResult[];
  provider_name: string;
  status: DiscoveryProviderStatus;
};

export type ArtistContentResponse = {
  top_tracks: ContentFetchResponse;
  albums: ContentFetchResponse;
};

export type ArtistContentOptions = {
  tracksLimit?: number;
  albumsLimit?: number;
  knownIds?: readonly DiscoverySource[];
};

export type AlbumTracksRequest = {
  provider: string;
  externalId: string;
  limit?: number | undefined;
  albumTitle?: string | undefined;
  albumArtist?: string | undefined;
  mbExternalId?: string | undefined;
  knownIds?: readonly DiscoverySource[] | undefined;
  signal?: AbortSignal | undefined;
};

export type EnrichmentResponse = {
  has_content: boolean;
  mbid: string;
  genres: string[];
  year: number;
  rating: number;
  rating_votes: number;
  primary_type: string;
  secondary_types: string[];
  external_ids: Record<string, string>;
  artwork_url: string;
};

export type DeezerEnrichmentResponse = {
  has_content: boolean;
  bpm: number;
  gain: number;
  explicit: boolean;
  label: string;
  genres: string[];
  upc: string;
  record_type: string;
  featured_artists?: unknown[];
};

export type EnrichmentLookup = {
  kind: DiscoveryKind;
  title?: string | undefined;
  subtitle?: string | null | undefined;
  mbid?: string | undefined;
  signal?: AbortSignal | undefined;
};

export type DeezerLookup = {
  kind: DiscoveryKind;
  title: string;
  subtitle?: string | null | undefined;
  signal?: AbortSignal | undefined;
};

export type LibraryAlbum = {
  album: string;
  artist: string;
  artwork_url: string | null;
  year: number | null;
  track_count: number;
};

export type LibraryAlbumsQuery = {
  q?: string;
  sort?: 'recent' | 'az' | 'year';
  limit?: number;
  offset?: number;
};

export type LibraryAlbumsPage = { items: LibraryAlbum[]; total: number };
