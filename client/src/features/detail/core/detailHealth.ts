import { isAbort } from '@shared/failure';
import type { DiscoveryProviderStatus } from '@shared/catalog';
import { hasDegradedStatus } from '@features/detail/core/contentStatus';

export type EnrichmentProvider = 'musicbrainz' | 'deezer';

export type ContentFetch = 'album_tracks' | 'artist_content' | 'related_tracks';

export const HEALTH_KEYS = [
  'enrichment_musicbrainz_ok',
  'enrichment_musicbrainz_failed',
  'enrichment_deezer_ok',
  'enrichment_deezer_failed',
  'content_album_tracks_ok',
  'content_album_tracks_failed',
  'content_artist_content_ok',
  'content_artist_content_failed',
  'content_related_tracks_ok',
  'content_related_tracks_failed',
] as const;

type HealthKey = (typeof HEALTH_KEYS)[number];

export interface DetailHealth {
  count: (key: HealthKey) => void;
  flush: () => void;
  reset: () => void;
}

export type FetchOutcome = 'ok' | 'failed';

export function outcomeOf(served: boolean): FetchOutcome {
  return served ? 'ok' : 'failed';
}

export function recordEnrichmentOutcome(
  health: DetailHealth,
  provider: EnrichmentProvider,
  outcome: FetchOutcome,
): void {
  health.count(`enrichment_${provider}_${outcome}`);
}

export function recordContentFetchOutcome(
  health: DetailHealth,
  fetch: ContentFetch,
  outcome: FetchOutcome,
): void {
  health.count(`content_${fetch}_${outcome}`);
}

export async function fetchTallyingOutcome<T extends { status: DiscoveryProviderStatus }>(
  health: DetailHealth,
  fetch: ContentFetch,
  run: () => Promise<T>,
): Promise<T> {
  try {
    const response = await run();
    recordContentFetchOutcome(health, fetch, outcomeOf(!hasDegradedStatus(response)));
    return response;
  } catch (error) {
    if (!isAbort(error)) recordContentFetchOutcome(health, fetch, 'failed');
    throw error;
  }
}
