import { markSessionExpired, stampCredentials } from '@shared/auth';
import { CORRELATION_HEADER, newCorrelationId } from '@shared/apiClient/adapters/correlationId';
import { ContractError, isSessionRefusal } from '@shared/failure';
import { idPathSegment, parseTrackId, type TrackId } from '@shared/catalog';
import { apiFetch, apiSend, authorization, logFailure } from '@shared/apiClient/adapters/http';
import { apiBase } from '@shared/apiConfig';
import type { components } from '@shared/apiClient/core/wire.generated';
import {
  asArray,
  asHttpsUrl,
  asRecord,
  asString,
  nullableString,
} from '@shared/apiClient/core/wireDecoders';
import { startDeadline } from '@shared/timing';

const AUDIO_STREAM_ROUTE = '/v1/tracks/{id}/audio';

export function audioStreamUrl(trackId: TrackId): string {
  return `${apiBase()}/v1/tracks/${idPathSegment(trackId)}/audio`;
}

export async function audioRequestHeaders(): Promise<Record<string, string>> {
  const correlationId = newCorrelationId();
  return {
    ...(correlationId === undefined ? {} : { [CORRELATION_HEADER]: correlationId }),
    ...(await authorizationHeaderOrNone(correlationId)),
  };
}

async function authorizationHeaderOrNone(
  correlationId: string | undefined,
): Promise<Record<string, string>> {
  const sentWith = stampCredentials();
  try {
    return { Authorization: await authorization(AUDIO_STREAM_ROUTE, correlationId) };
  } catch (error) {
    if (isSessionRefusal(error)) markSessionExpired(sentWith);
    logFailure('GET', AUDIO_STREAM_ROUTE, correlationId, error);
    return {};
  }
}

export interface ResolvedAudioUrl {
  trackId: TrackId;
  url: string;
  version: string;
}

export async function recoverAudio(trackId: TrackId): Promise<void> {
  await apiFetch(`/v1/tracks/${idPathSegment(trackId)}/audio/recover`, {
    method: 'POST',
  });
}

const AUDIO_URLS_TIMEOUT_MS = 2500;

function decodeTrackId(value: unknown, at: string): TrackId {
  const parsed = parseTrackId(asString(value, at));
  if (!parsed.ok) throw new ContractError(at, 'not a valid id shape');
  return parsed.value;
}

function decodeResolvedAudioUrl(value: unknown, at: string): ResolvedAudioUrl {
  const r = asRecord(value, at);
  return {
    trackId: decodeTrackId(r.track_id, `${at}.track_id`),
    url: asHttpsUrl(r.url, `${at}.url`),
    version: nullableString(r.version, `${at}.version`) ?? '',
  };
}

function decodeAudioUrls(value: unknown, at: string): ResolvedAudioUrl[] {
  const r = asRecord(value, at);
  return asArray(r.urls, `${at}.urls`).map((item, i) =>
    decodeResolvedAudioUrl(item, `${at}.urls[${i}]`),
  );
}

function postAudioUrls(trackIds: readonly TrackId[], signal: AbortSignal): Promise<unknown> {
  const body = {
    track_ids: [...trackIds],
  } satisfies components['schemas']['ResolveAudioURLsRequest'];
  return apiSend('/v1/audio-urls', 'POST', body, { signal });
}

export async function fetchAudioUrls(trackIds: readonly TrackId[]): Promise<ResolvedAudioUrl[]> {
  if (trackIds.length === 0) return [];
  const deadline = startDeadline(undefined, AUDIO_URLS_TIMEOUT_MS);
  try {
    return decodeAudioUrls(await postAudioUrls(trackIds, deadline.signal), 'audio-urls');
  } finally {
    deadline.release();
  }
}
