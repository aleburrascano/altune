import { useEffect, useRef } from 'react';

import { useRecordEvent } from '@shared/telemetry';
import type {
  DiscoveryProviderInfo,
  DiscoveryProviderStatus,
  DiscoverySearchResponse,
} from '@shared/catalog';

export function useDegradedSearchTelemetry(searchData: DiscoverySearchResponse | undefined): void {
  const recordEvent = useRecordEvent();
  const recordRef = useRef(recordEvent);
  const reportedFor = useRef<string | null>(null);

  useEffect(() => {
    recordRef.current = recordEvent;
  });

  const key = searchData ? (searchData.search_id ?? searchData.query_norm) : null;

  useEffect(() => {
    if (key === null || searchData === undefined || reportedFor.current === key) return;
    reportedFor.current = key;
    recordRef.current.mutate({
      type: 'search_degraded',
      search_id: searchData.search_id,
      payload: {
        result_count: searchData.results.length,
        degraded_providers: degradedProviders(searchData.providers),
      },
    });
  }, [key, searchData]);
}

interface DegradedProvider {
  [field: string]: string;
  provider: string;
  status: DiscoveryProviderStatus;
}

function degradedProviders(providers: readonly DiscoveryProviderInfo[]): DegradedProvider[] {
  const degraded: DegradedProvider[] = [];
  for (const { provider, status } of providers) {
    if (status !== 'ok') degraded.push({ provider, status });
  }
  return degraded;
}
