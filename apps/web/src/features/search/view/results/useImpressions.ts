import type { Hit } from '@features/search/core/hit';
import type { SearchPage } from '@features/search/core/resultPage';
import type { VisibilityWatch } from '@features/search/ports/searchPorts';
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
): RefObject<HTMLDivElement> {
  const telemetry = useTelemetry();
  const { watchVisibility } = useSearchPorts();
  const container = useRef<HTMLDivElement>(null);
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
    return () => {
      watching.current = null;
      watch.disconnect();
    };
  }, [page, query, telemetry, watchVisibility]);

  useEffect(() => {
    const watch = watching.current;
    container.current?.querySelectorAll(RESULT_ROWS).forEach((row) => {
      watch?.observe(row);
    });
  });

  return container;
}
