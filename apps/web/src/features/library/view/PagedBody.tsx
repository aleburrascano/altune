import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import type { ActionName } from '@shared/telemetry';
import {
  beginListEndNear,
  endLibraryFirstPageShown,
  endNextPageShown,
  recordEnded,
  recordStarted,
  useTelemetry,
} from '@shared/telemetry';
import type { FailedText } from '@shared/ui';
import { EmptyState, failureReason, Loading, RetryNotice } from '@shared/ui';
import type { ReactNode } from 'react';
import { useEffect, useRef } from 'react';

const LIBRARY_SUBJECT = 'library';
const PAGE_SUBJECT = 'library-page';

interface PagedQuery {
  readonly status: 'pending' | 'error' | 'success';
  readonly error: unknown;
  readonly hasNextPage: boolean;
  readonly isFetchingNextPage: boolean;
  readonly isFetchNextPageError: boolean;
  readonly fetchNextPage: () => Promise<unknown>;
  readonly refetch: () => Promise<unknown>;
}

interface PagedBodyProps {
  query: PagedQuery;
  count: number;
  failed: FailedText;
  retryAction: ActionName;
  loadingText: string;
  emptyText: string;
  emptyTitle?: string | undefined;
  emptyAction?: ReactNode | undefined;
  children: ReactNode;
}

function loadFailureText(error: unknown, failed: FailedText): string {
  return failed({ reason: failureReason(failureKindOf(error)) });
}

function usePagingEvents(query: PagedQuery, count: number): () => void {
  const telemetry = useTelemetry();
  const askedAt = useRef<number | null>(null);
  const firstShown = query.status === 'success';

  useEffect(() => {
    if (!firstShown) return;
    const opened = telemetry.journeys.take('library_opened', LIBRARY_SUBJECT);
    if (opened !== undefined) {
      recordEnded(telemetry, endLibraryFirstPageShown(opened, { requests: 1 }));
    }
  }, [firstShown, telemetry]);

  useEffect(() => {
    if (askedAt.current === null || count <= askedAt.current) return;
    askedAt.current = null;
    const near = telemetry.journeys.take('list_end_near', PAGE_SUBJECT);
    if (near !== undefined) recordEnded(telemetry, endNextPageShown(near));
  }, [count, telemetry]);

  return () => {
    askedAt.current = count;
    recordStarted(telemetry, beginListEndNear(telemetry.journeyEnv), PAGE_SUBJECT);
  };
}

export function PagedBody({
  query,
  count,
  failed,
  retryAction,
  loadingText,
  emptyText,
  emptyTitle,
  emptyAction,
  children,
}: PagedBodyProps) {
  const nearEnd = usePagingEvents(query, count);
  if (query.status === 'pending') return <Loading label={loadingText} />;
  if (query.status === 'error' && count === 0) {
    return (
      <RetryNotice
        text={loadFailureText(query.error, failed)}
        action={retryAction}
        error={query.error}
        onRetry={() => {
          void query.refetch();
        }}
      />
    );
  }
  if (count === 0) {
    return (
      <EmptyState title={emptyTitle} action={emptyAction}>
        {emptyText}
      </EmptyState>
    );
  }
  return (
    <>
      {children}
      {query.isFetchNextPageError && (
        <RetryNotice
          text={loadFailureText(query.error, failed)}
          action={retryAction}
          error={query.error}
          onRetry={() => {
            void query.fetchNextPage();
          }}
        />
      )}
      {query.hasNextPage && !query.isFetchNextPageError && (
        <ActionButton
          action="library-browse.more.load"
          className="btn"
          disabled={query.isFetchingNextPage}
          onAct={() => {
            nearEnd();
            void query.fetchNextPage();
          }}
        >
          {query.isFetchingNextPage
            ? strings.library.loading.status
            : strings.library.loadMore.action}
        </ActionButton>
      )}
    </>
  );
}
