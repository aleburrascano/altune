import type { ItemsView, ListView } from '@features/search/core/listView';
import type { ListShape } from '@features/search/view/hit/List';
import { HitList } from '@features/search/view/hit/List';
import type { RowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { ActionName } from '@shared/telemetry';
import { Loading, RetryNotice } from '@shared/ui';
import type { ReactNode } from 'react';
import { useId } from 'react';

interface HitListSectionProps {
  title: string;
  view: ListView;
  emptyText: string;
  actions: RowActions;
  retryAction: ActionName;
  onRetry: () => void;
  shape?: ListShape;
}

interface ListCaptionsProps {
  view: ItemsView;
}

export function ListCaptions({ view }: ListCaptionsProps) {
  return (
    <>
      {view.provider !== null && (
        <p className="caption">
          {strings.search.list.provider.status({ provider: view.provider })}
        </p>
      )}
      {view.partial && (
        <p role="note" className="caption">
          {strings.search.list.partial.status}
        </p>
      )}
    </>
  );
}

function ListContent({
  view,
  emptyText,
  actions,
  retryAction,
  onRetry,
  shape = 'rows',
}: Omit<HitListSectionProps, 'title'>): ReactNode {
  switch (view.kind) {
    case 'loading':
      return <Loading label={strings.search.list.loading.status} />;
    case 'error':
      return <RetryNotice text={view.text} action={retryAction} onRetry={onRetry} />;
    case 'pending':
      return (
        <div className="notice">
          <p role="status">{strings.search.list.pending.status}</p>
          <ActionButton action={retryAction} className="btn btn-sm" onAct={onRetry}>
            {strings.search.checkAgain.action}
          </ActionButton>
        </div>
      );
    case 'failed':
      return <RetryNotice text={view.text} action={retryAction} onRetry={onRetry} />;
    case 'empty':
      return (
        <div className="empty">
          <p>{view.why ?? emptyText}</p>
        </div>
      );
    case 'items':
      return (
        <>
          <HitList hits={view.items} actions={actions} shape={shape} />
          <ListCaptions view={view} />
        </>
      );
  }
}

export function HitListSection({
  title,
  view,
  emptyText,
  actions,
  retryAction,
  onRetry,
  shape,
}: HitListSectionProps) {
  const headingId = useId();
  return (
    <section aria-labelledby={headingId} className="section">
      <div className="section-head">
        <h2 id={headingId} className="section-title">
          {title}
        </h2>
      </div>
      <ListContent
        view={view}
        emptyText={emptyText}
        actions={actions}
        retryAction={retryAction}
        onRetry={onRetry}
        {...(shape === undefined ? null : { shape })}
      />
    </section>
  );
}
