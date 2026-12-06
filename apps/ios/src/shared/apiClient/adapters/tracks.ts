import { randomUuid } from '@shared/id';

import { clampLimit } from '@shared/apiClient/core/endpointLimits';
import { ContractError, fail, ok, type Result } from '@shared/failure';
import {
  setQueryParam,
  signalInit,
  withQuery,
  type ApiClient,
} from '@shared/apiClient/adapters/http';
import { LONG_REQUEST_TIMEOUT_MS } from '@shared/apiConfig';
import type { components } from '@shared/apiClient/core/wire.generated';
import {
  asTrackId,
  idPathSegment,
  type TrackId,
  ACQUISITION_STATUSES,
  type AcquisitionStatus,
  isFailed,
  type CreateTrackRequest,
  type FeaturedArtist,
  type ListTracksResponse,
  type TrackAcquisition,
  type TrackResponse,
} from '@shared/catalog';
import type { LibrarySort } from '@shared/apiClient/adapters/library';
import {
  asCount,
  parseArray,
  parseListEnvelope,
  asBoolean,
  asNumber,
  asRecord,
  asString,
  isRecord,
  member,
  nullableNumber,
  nullableString,
} from '@shared/apiClient/core/wireDecoders';
import { warn } from '@shared/log';

type OmitsUndefined<Wire> = { [Key in keyof Wire]?: Wire[Key] | undefined };

function parseFeaturedArtist(value: unknown, at: string): FeaturedArtist {
  const r = asRecord(value, at);
  return {
    name: asString(r.name, `${at}.name`),
    mbid: nullableString(r.mbid, `${at}.mbid`),
    deezer_id: nullableNumber(r.deezer_id, `${at}.deezer_id`),
  };
}

function decodeAcquisition(
  r: Record<string, unknown>,
  at: string,
  status: AcquisitionStatus,
  n: TrackNarrowers,
): TrackAcquisition {
  if (!isFailed(status)) return { acquisition_status: status, failure_reason: null };
  return {
    acquisition_status: status,
    failure_reason: n.nullableString(r.failure_reason, `${at}.failure_reason`),
    ...optionalFailureMessage(r, at, n),
  };
}

interface FailureMessageField {
  failure_message?: string | null;
}

function optionalFailureMessage(
  r: Record<string, unknown>,
  at: string,
  n: TrackNarrowers,
): FailureMessageField {
  if (r.failure_message === undefined) return {};
  return { failure_message: n.nullableString(r.failure_message, `${at}.failure_message`) };
}

interface TrackNarrowers {
  nullableString: (value: unknown, at: string) => string | null;
  nullableNumber: (value: unknown, at: string) => number | null;
}

const STRICT_NARROWERS: TrackNarrowers = { nullableString, nullableNumber };

const LENIENT_NARROWERS: TrackNarrowers = {
  nullableString: (value) => (typeof value === 'string' ? value : null),
  nullableNumber: (value) => (typeof value === 'number' ? value : null),
};

function buildTrackResponse(
  r: Record<string, unknown>,
  at: string,
  n: TrackNarrowers,
): TrackResponse {
  const status: AcquisitionStatus = member(
    r.acquisition_status,
    ACQUISITION_STATUSES,
    `${at}.acquisition_status`,
  );
  return {
    id: asTrackId(asString(r.id, `${at}.id`)),
    title: asString(r.title, `${at}.title`),
    artist: asString(r.artist, `${at}.artist`),
    identity_key: asString(r.identity_key, `${at}.identity_key`),
    album: n.nullableString(r.album, `${at}.album`),
    duration_seconds: n.nullableNumber(r.duration_seconds, `${at}.duration_seconds`),
    added_at: asString(r.added_at, `${at}.added_at`),
    artwork_url: n.nullableString(r.artwork_url, `${at}.artwork_url`),
    year: n.nullableNumber(r.year, `${at}.year`),
    genre: n.nullableString(r.genre, `${at}.genre`),
    track_number: n.nullableNumber(r.track_number, `${at}.track_number`),
    album_artist: n.nullableString(r.album_artist, `${at}.album_artist`),
    isrc: n.nullableString(r.isrc, `${at}.isrc`),
    audio_ref: n.nullableString(r.audio_ref, `${at}.audio_ref`),
    ...decodeAcquisition(r, at, status, n),
    ...optionalFeaturedArtists(r, at),
  };
}

interface FeaturedArtistsField {
  featured_artists?: readonly FeaturedArtist[];
}

function optionalFeaturedArtists(r: Record<string, unknown>, at: string): FeaturedArtistsField {
  if (r.featured_artists === undefined) return {};
  return {
    featured_artists: parseArray(r.featured_artists, `${at}.featured_artists`, parseFeaturedArtist),
  };
}

export function parseTrackResponse(value: unknown, at = 'TrackResponse'): TrackResponse {
  return buildTrackResponse(asRecord(value, at), at, STRICT_NARROWERS);
}

export function parseTrackResponseLenient(
  value: unknown,
  at = 'TrackResponse',
): Result<TrackResponse, ContractError> {
  if (!isRecord(value)) return fail(new ContractError(at, 'expected an object'));
  try {
    return ok(buildTrackResponse(value, at, LENIENT_NARROWERS));
  } catch (error) {
    if (error instanceof ContractError) return fail(error);
    throw error;
  }
}

function parseListTracksResponse(value: unknown, at = 'ListTracksResponse'): ListTracksResponse {
  const r = asRecord(value, at);
  return {
    ...parseListEnvelope(r, at, parseTrackResponse),
    limit: asNumber(r.limit, `${at}.limit`),
    offset: asNumber(r.offset, `${at}.offset`),
    has_more: asBoolean(r.has_more, `${at}.has_more`),
  };
}

const MAX_PAGE = 2000;

const MAX_ALL_TRACKS = 10_000;

function makeIdempotencyKey(): string {
  return randomUuid();
}

type FeaturingTracksResponse = Pick<ListTracksResponse, 'items' | 'total'>;

export interface BackfillFeaturedResult {
  scanned: number;
  updated: number;
  truncated: boolean;
  nextOffset: number;
}

function parseBackfillFeaturedResult(
  value: unknown,
  at = 'BackfillFeaturedResult',
): BackfillFeaturedResult {
  const r = asRecord(value, at);
  const scanned = asCount(r.scanned, `${at}.scanned`);
  const updated = asCount(r.updated, `${at}.updated`);
  if (updated > scanned) throw new ContractError(`${at}.updated`, 'exceeds scanned');
  const truncated = asBoolean(r.truncated, `${at}.truncated`);
  const nextOffset = asCount(r.next_offset, `${at}.next_offset`);
  return { scanned, updated, truncated, nextOffset };
}

interface AllTracksParams {
  q?: string;
  sort?: LibrarySort;
  signal?: AbortSignal;
}

interface AllTracksResult {
  items: readonly TrackResponse[];
  truncated: boolean;
}

interface GetTracksParams {
  limit: number;
  offset: number;
  q?: string;
  album_key?: string;
  artist_key?: string;
  sort?: LibrarySort;
}

export function createTracksApi({ apiFetch, apiSend }: Pick<ApiClient, 'apiFetch' | 'apiSend'>) {
  async function getTracks(
    params: GetTracksParams,
    signal?: AbortSignal,
  ): Promise<ListTracksResponse> {
    const qs = new URLSearchParams({
      limit: String(clampLimit('library_page', params.limit)),
      offset: String(params.offset),
    });
    setQueryParam(qs, 'q', params.q);
    setQueryParam(qs, 'album_key', params.album_key);
    setQueryParam(qs, 'artist_key', params.artist_key);
    if (params.sort) qs.set('sort', params.sort);
    return parseListTracksResponse(await apiFetch(withQuery('/v1/tracks', qs), signalInit(signal)));
  }

  async function getAllTracks(params: AllTracksParams): Promise<AllTracksResult> {
    const { signal, ...filter } = params;
    const items: TrackResponse[] = [];
    while (items.length < MAX_ALL_TRACKS) {
      if (signal?.aborted === true) {
        throw Object.assign(new Error('Aborted'), { name: 'AbortError' });
      }
      const page = await getTracks({ ...filter, limit: MAX_PAGE, offset: items.length }, signal);
      items.push(...page.items);
      if (!page.has_more || page.items.length === 0) return { items, truncated: false };
    }
    warn('[library] whole-library fetch hit its cap; truncating', { cap: MAX_ALL_TRACKS });
    return { items: items.slice(0, MAX_ALL_TRACKS), truncated: true };
  }

  async function createTrack(
    body: CreateTrackRequest,
    idempotencyKey: string = makeIdempotencyKey(),
  ): Promise<TrackResponse> {
    return parseTrackResponse(
      await apiSend(
        '/v1/tracks',
        'POST',
        body satisfies OmitsUndefined<components['schemas']['CreateTrackRequest']>,
        {
          headers: { 'Idempotency-Key': idempotencyKey },
        },
      ),
    );
  }

  async function deleteTrack(trackId: TrackId): Promise<void> {
    await apiFetch(`/v1/tracks/${idPathSegment(trackId)}`, { method: 'DELETE' });
  }

  async function retryAcquisition(trackId: TrackId): Promise<void> {
    await apiFetch(`/v1/tracks/${idPathSegment(trackId)}/retry`, { method: 'POST' });
  }

  async function listTracksFeaturing(
    fa: FeaturedArtist,
    signal?: AbortSignal,
  ): Promise<FeaturingTracksResponse> {
    const qs = new URLSearchParams();
    setQueryParam(qs, 'mbid', fa.mbid);
    if (fa.deezer_id != null) qs.set('deezer_id', String(fa.deezer_id));
    if (fa.name) qs.set('name', fa.name);
    const at = 'FeaturingTracksResponse';
    return parseListEnvelope(
      asRecord(await apiFetch(withQuery('/v1/tracks/featuring', qs), signalInit(signal)), at),
      at,
      parseTrackResponse,
    );
  }

  async function backfillFeaturedArtists(offset?: number): Promise<BackfillFeaturedResult> {
    const qs = new URLSearchParams();
    if (offset != null) qs.set('offset', String(offset));
    return parseBackfillFeaturedResult(
      await apiFetch(withQuery('/v1/tracks/featured-backfill', qs), {
        method: 'POST',
        timeoutMs: LONG_REQUEST_TIMEOUT_MS,
      }),
    );
  }

  async function reacquireTrack(trackId: TrackId): Promise<void> {
    await apiFetch(`/v1/tracks/${idPathSegment(trackId)}/reacquire`, { method: 'POST' });
  }

  return {
    getTracks,
    getAllTracks,
    createTrack,
    deleteTrack,
    retryAcquisition,
    listTracksFeaturing,
    backfillFeaturedArtists,
    reacquireTrack,
  };
}
