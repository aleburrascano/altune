import { useEffect, useRef } from 'react';
import {
  resultClickedEvent,
  searchDegradedEvent,
  searchFailedEvent,
  useTelemetry,
} from '@shared/telemetry';
import type { QueryFailureSource, RankedResult } from '@shared/telemetry';
import type { Hit, SearchPage } from '@features/search/core/hit';

const NO_RANKED: readonly RankedResult[] = [];

export interface ResultTap {
  readonly searchId: string | null;
  readonly onTap: (hit: Hit, position: number) => void;
}

function rankedOf(hit: Hit) {
  const source = hit.sources[0];
  return {
    kind: hit.kind,
    provider: source?.provider ?? null,
    externalId: source?.externalId ?? null,
    resultSignature: hit.resultSignature,
  };
}

export function useReportQueryFailure(error: unknown, source: QueryFailureSource): void {
  const telemetry = useTelemetry();
  const reported = useRef(new WeakSet());
  useEffect(() => {
    if (!(error instanceof Error) || reported.current.has(error)) return;
    reported.current.add(error);
    const event = searchFailedEvent(error, source);
    if (event !== null) telemetry.record(event);
  }, [error, source, telemetry]);
}

export function useReportDegradedSearch(page: SearchPage | undefined): void {
  const telemetry = useTelemetry();
  const reportedFor = useRef<string | null>(null);
  useEffect(() => {
    if (page === undefined || !page.partial) return;
    const key = page.searchId ?? page.query;
    if (reportedFor.current === key) return;
    reportedFor.current = key;
    telemetry.record(searchDegradedEvent(page.searchId, page.results.length, page.providers));
  }, [page, telemetry]);
}

export function useResultTap(page: SearchPage | undefined): ResultTap {
  const telemetry = useTelemetry();
  const searchId = page?.searchId ?? null;
  return {
    searchId,
    onTap: (hit, position) => {
      const tapped = {
        ...rankedOf(hit),
        title: hit.title,
        subtitle: hit.subtitle,
        confidence: hit.confidence,
      };
      const ranked = page === undefined ? NO_RANKED : page.results.map(rankedOf);
      telemetry.record(resultClickedEvent(searchId, tapped, position, ranked));
    },
  };
}
