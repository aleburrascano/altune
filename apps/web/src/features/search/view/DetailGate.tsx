import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import type { Hit, HitSource } from '@features/search/core/hit';
import { Loading, RetryNotice } from '@features/search/view/Notices';
import type { DetailState } from '@features/search/view/useDetailHit';

interface DetailGateProps {
  detail: DetailState;
  children: (hit: Hit, source: HitSource, backTo: string) => ReactNode;
}

export function DetailGate({ detail, children }: DetailGateProps) {
  switch (detail.status) {
    case 'loading':
      return <Loading label="Loading…" />;
    case 'failed':
      return <RetryNotice text={detail.text} onRetry={detail.retry} />;
    case 'missing':
      return (
        <section aria-labelledby="missing-title" className="grid gap-2">
          <h1 id="missing-title">We couldn't find that</h1>
          <p className="muted">
            This page was opened without enough to find it again, or it is no longer in the results.
          </p>
          <p>
            <Link to={detail.backTo}>Search for it again</Link>
          </p>
        </section>
      );
    case 'ready':
      return <>{children(detail.hit, detail.source, detail.backTo)}</>;
  }
}
