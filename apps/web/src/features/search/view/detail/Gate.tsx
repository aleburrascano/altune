import type { Hit, HitSource } from '@features/search/core/hit';
import type { DetailState } from '@features/search/view/detail/useDetailHit';
import { strings } from '@generated/strings';
import { Loading, RetryNotice } from '@shared/ui';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';

interface DetailGateProps {
  detail: DetailState;
  children: (hit: Hit, source: HitSource, backTo: string) => ReactNode;
}

export function DetailGate({ detail, children }: DetailGateProps) {
  switch (detail.status) {
    case 'loading':
      return <Loading label={strings.library.loading.status} />;
    case 'failed':
      return <RetryNotice text={detail.text} onRetry={detail.retry} />;
    case 'missing':
      return (
        <section aria-labelledby="missing-title" className="grid gap-2">
          <h1 id="missing-title">{strings.search.detail.missing.title}</h1>
          <p className="muted">
            This page was opened without enough to find it again, or it is no longer in the results.
          </p>
          <p>
            <Link to={detail.backTo}>{strings.search.detail.missing.action}</Link>
          </p>
        </section>
      );
    case 'ready':
      return <>{children(detail.hit, detail.source, detail.backTo)}</>;
  }
}
