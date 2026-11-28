import { useQuery, type QueryFunctionContext } from '@tanstack/react-query';

import type { UnreleasedSearchHit } from '@features/discovery/core/unreleased';
import { discoveryKeys, STALE } from '@shared/query';

import { isSearchableQuery, normalizeQuery } from '@features/discovery/core/searchPaging';
import { useReportQueryFailure } from '@features/discovery/view/useReportQueryFailure';
import type { DiscoverPort } from '@features/discovery/ports/ports';
import { useDiscoverPort } from '@features/discovery/view/DiscoveryProvider';

const NO_HITS: UnreleasedSearchHit[] = [];

function unreleasedSearchOptions(trimmed: string, port: DiscoverPort) {
  return {
    queryKey: discoveryKeys.unreleasedSearch(trimmed),
    queryFn: ({ signal }: QueryFunctionContext) => port.searchUnreleasedTracks(trimmed, signal),
    enabled: isSearchableQuery(trimmed),
    staleTime: STALE.minute,
    retry: false,
  };
}

export function useUnreleasedSearch(committedQuery: string): UnreleasedSearchHit[] {
  const trimmed = normalizeQuery(committedQuery);
  const options = unreleasedSearchOptions(trimmed, useDiscoverPort());
  const { data: response, error } = useQuery(options);
  useReportQueryFailure(error, 'unreleased_search');
  return response?.items ?? NO_HITS;
}
