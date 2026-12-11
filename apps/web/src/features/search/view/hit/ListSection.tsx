import { hitKey } from '@features/search/core/display';
import type { ListView } from '@features/search/view/listView';
import { ResultRow } from '@features/search/view/ResultRow';
import type { RowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { Loading, RetryNotice } from '@shared/ui';
import type { ReactNode } from 'react';
import { useId } from 'react';

interface HitListSectionProps {
  title: string;
  view: ListView;
  emptyText: string;
  actions: RowActions;
  onRetry: () => void;
}

function Body({
  view,
  emptyText,
  actions,
  onRetry,
}: Omit<HitListSectionProps, 'title'>): ReactNode {
  switch (view.kind) {
    case 'loading':
      return <Loading label={strings.library.loading.status} />;
    case 'error':
      return <RetryNotice text={view.text} onRetry={onRetry} />;
    case 'pending':
      return (
        <div className="notice">
          <p role="status" className="muted">
            {strings.search.list.pending.status}
          </p>
          <button type="button" className="button" onClick={onRetry}>
            {strings.search.checkAgain.action}
          </button>
        </div>
      );
    case 'failed':
      return (
        <RetryNotice
          text="Couldn't load this from its source right now. Try again."
          onRetry={onRetry}
        />
      );
    case 'empty':
      return <p className="muted">{emptyText}</p>;
    case 'items':
      return (
        <ul className="result-list">
          {view.items.map((hit, index) => (
            <ResultRow key={hitKey(hit, index)} hit={hit} actions={actions} position={index} />
          ))}
        </ul>
      );
  }
}

export function HitListSection({ title, view, emptyText, actions, onRetry }: HitListSectionProps) {
  const headingId = useId();
  return (
    <section aria-labelledby={headingId} className="grid gap-2">
      <h2 id={headingId} className="section-title">
        {title}
      </h2>
      <Body view={view} emptyText={emptyText} actions={actions} onRetry={onRetry} />
    </section>
  );
}
