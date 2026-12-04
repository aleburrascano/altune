import type { UseQueryOptions } from '@tanstack/react-query';

import type { DiscoveryKind, DiscoveryResult, DiscoverySearchResponse } from '@shared/catalog';
import { detailKeys, STALE } from '@shared/query';

export interface DiscoverySearchParams {
  q: string;
  kinds?: readonly DiscoveryKind[];
  limit?: number;
  offset?: number;
  saveHistory?: boolean;
  searchId?: string;
}

export interface DiscoverySearchPort {
  searchDiscovery: (
    params: DiscoverySearchParams,
    signal?: AbortSignal,
  ) => Promise<DiscoverySearchResponse>;
}

export function resolveEntityQuery(
  kind: DiscoveryKind,
  q: string,
  limit: number,
  port: DiscoverySearchPort,
): UseQueryOptions<readonly DiscoveryResult[]> {
  return {
    queryKey: detailKeys.resolveEntity(kind, q, limit),
    queryFn: async ({ signal }) => {
      const res = await port.searchDiscovery(
        { q, kinds: [kind], limit, saveHistory: false },
        signal,
      );
      return res.results;
    },
    staleTime: STALE.halfHour,
  };
}
