import type { Hit, HitSource } from '@features/search/core/hit';
import type { DetailState } from '@features/search/view/detail/useDetailHit';
import { strings } from '@generated/strings';
import type { ActionName } from '@shared/telemetry';
import { Loading, RetryNotice } from '@shared/ui';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';

interface DetailGateProps {
  detail: DetailState;
  retryAction: ActionName;
  children: (hit: Hit, source: HitSource, backTo: string) => ReactNode;
}

export function DetailGate({ detail, retryAction, children }: DetailGateProps) {
  switch (detail.status) {
    case 'loading':
      return (
        <div className="sx-wrap">
          <Loading label={strings.search.detail.loading.status} />
        </div>
      );
    case 'failed':
      return (
        <div className="sx-wrap">
          <RetryNotice text={detail.text} action={retryAction} onRetry={detail.retry} />
        </div>
      );
    case 'missing':
      return (
        <section aria-labelledby="missing-title" className="sx-wrap">
          <div className="empty">
            <h1 id="missing-title">{strings.search.detail.missing.title}</h1>
            <p>{strings.search.detail.missing.failed}</p>
            <Link to={detail.backTo} className="btn">
              {strings.search.detail.missing.action}
            </Link>
          </div>
        </section>
      );
    case 'ready':
      return <>{children(detail.hit, detail.source, detail.backTo)}</>;
  }
}
