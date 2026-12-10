import type { CreateTrackRequest, ListTracksResponse, TrackResponse } from '@shared/catalog';
import type { Present, WireQuery } from '@shared/wire';
import type { DiscoverySearchPort } from '@features/search/core/resolveEntityQuery';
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
} from '@features/search/core/content';
import type { DetailHealth } from '@features/search/core/detailHealth';
import type {
  UnreleasedTracksRequest,
  UnreleasedTracksResponse,
} from '@features/search/core/unreleasedTracks';

type TracksPageParams = Omit<Present<WireQuery<'/v1/tracks', 'get'>, 'limit' | 'offset'>, 'sort'>;

export interface DetailPort extends DiscoverySearchPort {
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
  createTrack: (body: CreateTrackRequest) => Promise<TrackResponse>;
  getTracks: (params: TracksPageParams, signal?: AbortSignal) => Promise<ListTracksResponse>;
  getLibraryAlbums: (
    query?: LibraryAlbumsQuery,
    signal?: AbortSignal,
  ) => Promise<LibraryAlbumsPage>;
  health: DetailHealth;
  warn: (message: string, detail: Record<string, unknown>) => void;
}
