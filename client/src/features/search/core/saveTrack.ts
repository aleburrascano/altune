import { type ErrorCopy, unhandled } from '@shared/failure';
import {
  type CatalogSourceRef,
  type CreateTrackRequest,
  type DiscoveryResult,
  type TrackId,
  type TrackResponse,
  OPTIMISTIC_TRACK_ID_PREFIX,
  asOptimisticTrackId,
  canRetry,
  isFailed,
  isPending,
} from '@shared/catalog';
import { trackExtras, type TrackExtras } from '@features/search/core/trackExtras';
import type { OwnedTrack } from '@features/search/core/ownedTrack';

const MAX_CATALOG_SOURCES = 16;

function catalogSources(picked: DiscoveryResult): CatalogSourceRef[] {
  return picked.sources
    .filter((s) => s.external_id !== '')
    .slice(0, MAX_CATALOG_SOURCES)
    .map((s) => ({ provider: s.provider, external_id: s.external_id }));
}

type PinnedRecording = Pick<CreateTrackRequest, 'mbid' | 'explicit' | 'sources'>;

function isBoolean(value: unknown): value is boolean {
  return typeof value === 'boolean';
}

function nonEmptyOrUndefined<T extends string | unknown[]>(value: T | null): T | undefined {
  return value !== null && value.length > 0 ? value : undefined;
}

const MBID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function canonicalMbid(mbid: string | null): string | undefined {
  return mbid !== null && MBID.test(mbid) ? mbid : undefined;
}

function pinnedRecording(picked: DiscoveryResult, te: TrackExtras): PinnedRecording {
  const explicit = picked.extras['explicit'];
  return {
    mbid: canonicalMbid(te.mbid),
    explicit: isBoolean(explicit) ? explicit : undefined,
    sources: nonEmptyOrUndefined(catalogSources(picked)),
  };
}

function displayFields(picked: DiscoveryResult, te: TrackExtras) {
  return {
    title: picked.title,
    artist: picked.subtitle ?? '',
    duration_seconds: te.durationSeconds != null ? Math.floor(te.durationSeconds) : null,
    artwork_url: picked.image_url,
  };
}

function tagFields(te: TrackExtras) {
  return {
    album: te.album,
    isrc: te.isrc,
    year: te.year,
    genre: te.genre,
    album_artist: te.albumArtist,
    track_number: te.trackPosition,
  };
}

export function toCreateTrackRequest(picked: DiscoveryResult): CreateTrackRequest {
  const te = trackExtras(picked.extras);
  return {
    ...displayFields(picked, te),
    ...tagFields(te),
    ...(te.featuredArtists.length > 0 ? { featured_artists: te.featuredArtists } : {}),
    source_url: picked.sources.find((s) => s.provider === 'soundcloud')?.url ?? null,
    ...pinnedRecording(picked, te),
  };
}

export interface SaveInput {
  readonly body: CreateTrackRequest;
  readonly identityKey: string;
}

export function toSaveInput(picked: DiscoveryResult): SaveInput {
  if (picked.identity_key === undefined) {
    throw new Error('a track result arrived without an identity_key');
  }
  return { body: toCreateTrackRequest(picked), identityKey: picked.identity_key };
}

export function optimisticTrackId(input: SaveInput): TrackId {
  return asOptimisticTrackId(input.identityKey);
}

export function isOptimisticTrackId(id: TrackId): boolean {
  return id.startsWith(OPTIMISTIC_TRACK_ID_PREFIX);
}

export function optimisticTrack(input: SaveInput, addedAt: string): TrackResponse {
  const { body } = input;
  return {
    id: optimisticTrackId(input),
    identity_key: input.identityKey,
    title: body.title,
    artist: body.artist,
    album: body.album,
    duration_seconds: body.duration_seconds,
    added_at: addedAt,
    acquisition_status: 'pending',
    artwork_url: body.artwork_url,
    failure_reason: null,
    year: body.year ?? null,
    genre: body.genre ?? null,
    track_number: body.track_number ?? null,
    album_artist: body.album_artist ?? null,
    isrc: body.isrc ?? null,
    audio_ref: null,
    ...(body.featured_artists ? { featured_artists: body.featured_artists } : {}),
  };
}

export interface SaveFailure {
  copy: ErrorCopy;
  isRetryable: boolean;
  trackId?: TrackId;
}

export type SaveControlState = 'add' | 'saving' | 'ready' | 'failed' | 'rejected';

export type SaveState = SaveControlState | 'disabled';

export function saveControlInteractive(state: SaveState): boolean {
  return state === 'add' || state === 'failed';
}

export function saveDisplayState(state: SaveState): SaveControlState {
  return state === 'disabled' ? 'add' : state;
}

export function saveControlState(owned: OwnedTrack | null): SaveControlState {
  if (owned === null) {
    return 'add';
  }
  if (isFailed(owned.acquisitionStatus)) {
    return 'failed';
  }
  if (isPending(owned.acquisitionStatus)) {
    return 'saving';
  }
  return 'ready';
}

export function saveControlLabel(state: SaveControlState, title: string): string {
  switch (state) {
    case 'saving':
      return `${title} downloading`;
    case 'ready':
      return `${title} in library`;
    case 'failed':
      return `Retry saving ${title}`;
    case 'rejected':
      return `Couldn't save ${title}`;
    case 'add':
      return `Save ${title}`;
    default:
      return unhandled(state);
  }
}

export function saveControlText(state: SaveControlState): string {
  switch (state) {
    case 'saving':
      return 'Saving…';
    case 'ready':
      return 'Saved';
    case 'failed':
      return 'Retry';
    case 'rejected':
      return "Can't save";
    case 'add':
      return 'Save';
    default:
      return unhandled(state);
  }
}

export function ownedRetryTrackId(owned: OwnedTrack | null): TrackId | null {
  if (owned === null || !canRetry(owned.acquisitionStatus)) {
    return null;
  }
  return isOptimisticTrackId(owned.trackId) ? null : owned.trackId;
}

const SENTENCE_END = /[.!?]$/;

export function saveFailureBanner(failure: SaveFailure): string {
  const { title, body } = failure.copy;
  const sentence = SENTENCE_END.test(body) ? body : `${body}.`;
  const nextStep = failure.isRetryable ? ' Tap Retry.' : '';
  return `${title}. ${sentence}${nextStep}`;
}

export const SAVE_ALL_CONCURRENCY = 4;
