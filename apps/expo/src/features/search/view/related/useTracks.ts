import { skipToken, useQuery, type QueryFunctionContext } from '@tanstack/react-query';
import type { DiscoveryResult, DiscoverySource } from '@shared/catalog';
import { detailKeys, STALE } from '@shared/query';

import { contentFailure, type ContentFailure } from '@features/search/core/contentStatus';
import { fetchTallyingOutcome } from '@features/search/core/fetchHealth';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useDetailPort } from '@features/search/view/detail/Provider';
import { useContentFetchRetry } from '@features/search/view/useContentFetchRetry';

const RELATED_LIMIT = 20;

interface UseRelatedTracksParams {
  sources: readonly DiscoverySource[];
}

interface UseRelatedTracksReturn {
  relatedTracks: readonly DiscoveryResult[];
  isLoading: boolean;
  isError: boolean;
  failure: ContentFailure | null;
}

function fetchRelated(
  port: DetailPort,
  scSource: DiscoverySource,
  signal: AbortSignal | undefined,
) {
  return fetchTallyingOutcome(port.health, 'related_tracks', () =>
    port.getRelatedTracks('soundcloud', scSource.external_id, RELATED_LIMIT, signal),
  );
}

function relatedTracksOptions(port: DetailPort, scSource: DiscoverySource | null) {
  return {
    queryKey: detailKeys.relatedTracks(scSource?.external_id ?? ''),
    queryFn:
      scSource === null
        ? skipToken
        : ({ signal }: QueryFunctionContext) => fetchRelated(port, scSource, signal),
    staleTime: STALE.halfHour,
  } as const;
}

function useRelatedTracksQuery(scSource: DiscoverySource | null) {
  const port = useDetailPort();
  const retry = useContentFetchRetry();
  return useQuery({ ...relatedTracksOptions(port, scSource), retry });
}

type RelatedTracksQuery = ReturnType<typeof useRelatedTracksQuery>;

const NO_RELATED_TRACKS: readonly DiscoveryResult[] = [];

function relatedTracksItems(query: RelatedTracksQuery): readonly DiscoveryResult[] {
  return query.data?.status === 'ok' ? query.data.items : NO_RELATED_TRACKS;
}

function relatedTracksResult(query: RelatedTracksQuery): UseRelatedTracksReturn {
  const failure = contentFailure(query.isError, query.error, query.data);
  return {
    relatedTracks: relatedTracksItems(query),
    isLoading: query.isLoading,
    isError: failure !== null,
    failure,
  };
}

export function useRelatedTracks({ sources }: UseRelatedTracksParams): UseRelatedTracksReturn {
  const scSource = sources.find((s) => s.provider === 'soundcloud') ?? null;
  return relatedTracksResult(useRelatedTracksQuery(scSource));
}
