import type { UseQueryOptions } from '@tanstack/react-query';

import type { DiscoveryKind, DiscoveryResult } from '@shared/catalog';
import { detailKeys, STALE } from '@shared/query';
import type { DetailPort } from '@features/detail/ports/ports';

export type DiscoverySearchPort = Pick<DetailPort, 'searchDiscovery'>;

export function resolveEntityQuery(
  kind: DiscoveryKind,
  q: string,
  limit: number,
  port: DiscoverySearchPort,
): UseQueryOptions<DiscoveryResult[]> {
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
