import type { Hit } from '@features/search/core/hit';
import type { SearchPage } from '@features/search/core/resultPage';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import type { ImpressionHit } from '@shared/telemetry';
import {
  isVisible,
  recordImpression,
  shouldEmitImpression,
  useTelemetry,
  VISIBLE_FROM,
} from '@shared/telemetry';
import type { RefObject } from 'react';
import { useEffect, useRef } from 'react';

const RESULT_ROWS = '.sx-top, li.hit:not(.lib), li.sx-card';

function impressionOf(hit: Hit): ImpressionHit {
  return {
    resultSignature: hit.resultSignature,
    provider: hit.sources[0]?.provider ?? null,
    confidence: hit.confidence,
  };
}

export function useImpressions(
  page: SearchPage | undefined,
  query: string,
  shownFilter: string,
): RefObject<HTMLDivElement> {
  const telemetry = useTelemetry();
  const { watchVisibility } = useSearchPorts();
  const container = useRef<HTMLDivElement>(null);
  const emittedFor = useRef<string | null>(null);

  useEffect(() => {
    const root = container.current;
    if (page === undefined || root === null) return;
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
      watch.disconnect();
    }, VISIBLE_FROM);
    root.querySelectorAll(RESULT_ROWS).forEach((row) => {
      watch.observe(row);
    });
    return () => {
      watch.disconnect();
    };
  }, [page, query, shownFilter, telemetry, watchVisibility]);

  return container;
}
