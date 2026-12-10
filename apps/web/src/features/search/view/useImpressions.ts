import { useEffect, useRef } from 'react';
import type { RefObject } from 'react';
import {
  VISIBLE_FROM,
  impressionEvent,
  isVisible,
  shouldEmitImpression,
  useTelemetry,
} from '@shared/telemetry';
import type { ImpressionHit } from '@shared/telemetry';
import type { Hit, SearchPage } from '@features/search/core/hit';

const RESULT_ROWS = 'li.result-row:not(.unreleased-row)';

function impressionOf(hit: Hit): ImpressionHit {
  return {
    resultSignature: hit.resultSignature,
    provider: hit.sources[0]?.provider ?? null,
    confidence: hit.confidence,
  };
}

export function useImpressions(page: SearchPage | undefined): RefObject<HTMLDivElement> {
  const telemetry = useTelemetry();
  const container = useRef<HTMLDivElement>(null);
  const emittedFor = useRef<string | null>(null);

  useEffect(() => {
    const root = container.current;
    if (page === undefined || root === null || typeof IntersectionObserver === 'undefined') return;
    const { searchId, results } = page;
    const idle = !shouldEmitImpression({
      searchId,
      emittedFor: emittedFor.current,
      resultCount: results.length,
      visibleCount: 1,
    });
    if (idle || searchId === null) return;

    const observer = new IntersectionObserver(
      (entries) => {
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
        telemetry.record(impressionEvent(searchId, results.map(impressionOf)));
        observer.disconnect();
      },
      { threshold: [VISIBLE_FROM] },
    );
    root.querySelectorAll(RESULT_ROWS).forEach((row) => {
      observer.observe(row);
    });
    return () => {
      observer.disconnect();
    };
  });

  return container;
}
