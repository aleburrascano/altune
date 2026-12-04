import type {
  DiscoveryResult,
  DiscoverySearchResponse,
  CreateTrackRequest,
  TrackResponse,
} from '@shared/catalog';
import { asTrackId } from '@shared/catalog';
import {
  discoverySearchResponseFactory,
  listTracksResponseFactory,
  trackResponseFactory,
} from '@testing/factories';
import type { DetailPort } from '@features/search';

type ArtistContentResponse = Awaited<ReturnType<DetailPort['getArtistContent']>>;
type ContentFetchResponse = Awaited<ReturnType<DetailPort['getAlbumTracks']>>;
type DeezerEnrichmentResponse = Awaited<ReturnType<DetailPort['getDeezerEnrichment']>>;
type EnrichmentResponse = Awaited<ReturnType<DetailPort['getEnrichment']>>;
type AlbumGroup = Awaited<ReturnType<DetailPort['getLibraryAlbums']>>['items'][number];

export interface MemoryDetailSeed {
  tracks?: TrackResponse[];
  albums?: AlbumGroup[];
  discovery?: DiscoveryResult[];
  enrichment?: Record<string, EnrichmentResponse>;
  deezer?: Record<string, DeezerEnrichmentResponse>;
  albumTracks?: Record<string, ContentFetchResponse>;
  relatedTracksByExternalId?: Record<string, ContentFetchResponse>;
  artistContent?: Record<string, ArtistContentResponse>;
}

interface PageWindow {
  limit?: number | undefined;
  offset?: number | undefined;
}

function abortError(): Error {
  return Object.assign(new Error('The operation was aborted'), { name: 'AbortError' });
}

function rejectIfAborted(signal: AbortSignal | undefined): void {
  if (signal?.aborted === true) throw abortError();
}

async function resolveOnLaterTick<T>(
  signal: AbortSignal | undefined,
  produce: () => T,
): Promise<T> {
  rejectIfAborted(signal);
  await Promise.resolve();
  rejectIfAborted(signal);
  return produce();
}

function windowOf<T>(items: readonly T[], { limit, offset = 0 }: PageWindow): T[] {
  const end = limit === undefined ? items.length : offset + limit;
  return items.slice(offset, end);
}

function emptyContent(): ContentFetchResponse {
  return { items: [], provider_name: 'memory', status: 'ok' };
}

function emptyEnrichment(): EnrichmentResponse {
  return {
    has_content: false,
    mbid: '',
    genres: [],
    year: 0,
    rating: 0,
    rating_votes: 0,
    primary_type: '',
    secondary_types: [],
    external_ids: {},
    artwork_url: '',
  };
}

function emptyDeezer(): DeezerEnrichmentResponse {
  return {
    has_content: false,
    bpm: 0,
    gain: 0,
    explicit: false,
    label: '',
    genres: [],
    upc: '',
    record_type: '',
  };
}

function trackFrom(body: CreateTrackRequest, id: string): TrackResponse {
  return trackResponseFactory.build({
    id: asTrackId(id),
    title: body.title,
    artist: body.artist,
    album: body.album,
    duration_seconds: body.duration_seconds,
    added_at: '2024-01-01T00:00:00Z',
    acquisition_status: 'pending',
    failure_reason: null,
    artwork_url: body.artwork_url,
    year: body.year,
    genre: body.genre,
    track_number: body.track_number,
    album_artist: body.album_artist,
    isrc: body.isrc,
    ...(body.featured_artists === undefined ? {} : { featured_artists: body.featured_artists }),
  });
}

function trackPage(items: readonly TrackResponse[], limit: number, offset: number) {
  const served = windowOf(items, { limit, offset });
  return listTracksResponseFactory.build({
    items: [...served],
    total: items.length,
    limit,
    offset,
    has_more: offset + served.length < items.length,
  });
}

function discoveryPage(
  discovery: readonly DiscoveryResult[],
  params: { q: string; limit?: number | undefined; offset?: number | undefined },
): DiscoverySearchResponse {
  const offset = params.offset ?? 0;
  const results = windowOf(discovery, { limit: params.limit, offset });
  return discoverySearchResponseFactory.build({
    query: params.q,
    query_norm: params.q.trim().toLowerCase(),
    results: [...results],
    total: discovery.length,
    offset,
    has_more: offset + results.length < discovery.length,
  });
}

export type DetailWarning = [message: string, detail: Record<string, unknown>];

export interface RecordingDetailPort extends DetailPort {
  warnings: DetailWarning[];
}

export function recordWarnings(base: Omit<DetailPort, 'warn'>): RecordingDetailPort {
  const warnings: DetailWarning[] = [];
  return {
    ...base,
    warn: (message, detail) => {
      warnings.push([message, detail]);
    },
    warnings,
  };
}

export function createMemoryDetailPort(seed: MemoryDetailSeed = {}): RecordingDetailPort {
  const tracks = [...(seed.tracks ?? [])];
  const albums = [...(seed.albums ?? [])];
  const discovery = [...(seed.discovery ?? [])];
  const enrichment = { ...seed.enrichment };
  const deezer = { ...seed.deezer };
  const albumTracks = { ...seed.albumTracks };
  const relatedTracks = { ...seed.relatedTracksByExternalId };
  const artistContent = { ...seed.artistContent };
  const createdByKey = new Map<string, TrackResponse>();
  let created = 0;

  return recordWarnings({
    health: { count: () => undefined, flush: () => undefined, reset: () => undefined },
    searchDiscovery: (params, signal) =>
      resolveOnLaterTick(signal, () => discoveryPage(discovery, params)),
    getEnrichment: ({ title = '', signal }) =>
      resolveOnLaterTick(signal, () => enrichment[title] ?? emptyEnrichment()),
    getDeezerEnrichment: ({ title, signal }) =>
      resolveOnLaterTick(signal, () => deezer[title] ?? emptyDeezer()),
    getAlbumTracks: ({ albumTitle = '', signal }) =>
      resolveOnLaterTick(signal, () => albumTracks[albumTitle] ?? emptyContent()),
    getRelatedTracks: (_provider, externalId, _limit, signal) =>
      resolveOnLaterTick(signal, () => relatedTracks[externalId] ?? emptyContent()),
    getArtistContent: (_provider, externalId, _options, signal) =>
      resolveOnLaterTick(
        signal,
        () => artistContent[externalId] ?? { top_tracks: emptyContent(), albums: emptyContent() },
      ),
    getUnreleasedTracks: (_provider, _externalId, _request, signal) =>
      resolveOnLaterTick(signal, () => ({ items: [], pending: false })),
    createTrack: async (body, idempotencyKey) => {
      const replayed = idempotencyKey === undefined ? undefined : createdByKey.get(idempotencyKey);
      if (replayed !== undefined) return replayed;
      created += 1;
      const track = trackFrom(body, `created-${created}`);
      tracks.push(track);
      if (idempotencyKey !== undefined) createdByKey.set(idempotencyKey, track);
      return track;
    },
    getTracks: ({ limit, offset }, signal) =>
      resolveOnLaterTick(signal, () => trackPage(tracks, limit, offset)),
    getLibraryAlbums: (query = {}, signal) =>
      resolveOnLaterTick(signal, () => ({ items: windowOf(albums, query), total: albums.length })),
  });
}
