import type {
  CreateTrackRequest,
  DiscoveryKind,
  DiscoverySearchResponse,
  ListTracksResponse,
  TrackResponse,
} from '@shared/catalog';
import type {
  AlbumTracksRequest,
  ArtistContentOptions,
  ArtistContentResponse,
  ContentFetchResponse,
  DeezerEnrichmentResponse,
  DeezerLookup,
  EnrichmentLookup,
  EnrichmentResponse,
  LibraryAlbumsPage,
  LibraryAlbumsQuery,
} from '@features/detail/core/content';
import type { DetailHealth } from '@features/detail/core/detailHealth';
import type {
  UnreleasedTracksRequest,
  UnreleasedTracksResponse,
} from '@features/detail/core/unreleased';

interface DiscoverySearchParams {
  q: string;
  kinds?: DiscoveryKind[];
  limit?: number;
  offset?: number;
  saveHistory?: boolean;
  searchId?: string;
}

interface TracksPageParams {
  limit: number;
  offset: number;
  q?: string;
}

export interface DetailPort {
  searchDiscovery: (
    params: DiscoverySearchParams,
    signal?: AbortSignal,
  ) => Promise<DiscoverySearchResponse>;
  getEnrichment: (params: EnrichmentLookup) => Promise<EnrichmentResponse>;
  getDeezerEnrichment: (params: DeezerLookup) => Promise<DeezerEnrichmentResponse>;
  getAlbumTracks: (request: AlbumTracksRequest) => Promise<ContentFetchResponse>;
  getRelatedTracks: (
    provider: string,
    externalId: string,
    limit?: number,
    signal?: AbortSignal,
  ) => Promise<ContentFetchResponse>;
  getArtistContent: (
    provider: string,
    externalId: string,
    options?: ArtistContentOptions,
    signal?: AbortSignal,
  ) => Promise<ArtistContentResponse>;
  getUnreleasedTracks: (
    provider: string,
    externalId: string,
    request: UnreleasedTracksRequest,
    signal?: AbortSignal,
  ) => Promise<UnreleasedTracksResponse>;
  createTrack: (body: CreateTrackRequest, idempotencyKey?: string) => Promise<TrackResponse>;
  getTracks: (params: TracksPageParams, signal?: AbortSignal) => Promise<ListTracksResponse>;
  getLibraryAlbums: (
    query?: LibraryAlbumsQuery,
    signal?: AbortSignal,
  ) => Promise<LibraryAlbumsPage>;
  health: DetailHealth;
  warn: (message: string, detail: Record<string, unknown>) => void;
}
