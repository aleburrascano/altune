import type { Hit } from '@features/search/core/hit';
import type { SearchPage } from '@features/search/core/resultPage';
import type { VisibilityWatch } from '@features/search/ports/searchPorts';
import type { RowWatch } from '@features/search/view/hit/WatchedRows';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import type { ImpressionHit } from '@shared/telemetry';
import {
  isVisible,
  recordImpression,
  shouldEmitImpression,
  useTelemetry,
  VISIBLE_FROM,
} from '@shared/telemetry';
import { useEffect, useMemo, useRef } from 'react';

function impressionOf(hit: Hit): ImpressionHit {
  return {
    resultSignature: hit.resultSignature,
    provider: hit.sources[0]?.provider ?? null,
    confidence: hit.confidence,
  };
}

export function useImpressions(page: SearchPage | undefined, query: string): RowWatch {
  const telemetry = useTelemetry();
  const { watchVisibility } = useSearchPorts();
  const rows = useRef(new Set<Element>());
  const emittedFor = useRef<string | null>(null);
  const watching = useRef<VisibilityWatch | null>(null);

  useEffect(() => {
    if (page === undefined) return;
    const { searchId, results } = page;
    const idle = !shouldEmitImpression({
      searchId,
      emittedFor: emittedFor.current,
      resultCount: results.length,
      visibleCount: 1,
    });
    if (idle || searchId === null) return;

    const watch = watchVisibility((entries) => {
      const visibleCount = entries.filter(
        (entry) => entry.isIntersecting && isVisible(entry.intersectionRatio),
      ).length;
      const due = shouldEmitImpression({
        searchId,
        emittedFor: emittedFor.current,
        resultCount: results.length,
        visibleCount,
      });
      if (!due) return;
      emittedFor.current = searchId;
      recordImpression(telemetry, searchId, query, results.map(impressionOf));
      watching.current = null;
      watch.disconnect();
    }, VISIBLE_FROM);
    watching.current = watch;
    rows.current.forEach((row) => {
      watch.observe(row);
    });
    return () => {
      watching.current = null;
      watch.disconnect();
    };
  }, [page, query, telemetry, watchVisibility]);

  return useMemo(
    () => ({
      add: (row: Element) => {
        rows.current.add(row);
        watching.current?.observe(row);
      },
      forget: (row: Element) => {
        rows.current.delete(row);
      },
    }),
    [],
  );
}
