import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import type { FailedText } from '@shared/ui';
import { failureReason, Loading, RetryNotice } from '@shared/ui';
import type { ReactNode } from 'react';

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
  loadingText: string;
  emptyText: string;
  children: ReactNode;
}

function loadFailureText(error: unknown, failed: FailedText): string {
  return failed({ reason: failureReason(failureKindOf(error)) });
}

export function PagedBody({
  query,
  count,
  failed,
  loadingText,
  emptyText,
  children,
}: PagedBodyProps) {
  if (query.status === 'pending') return <Loading label={loadingText} />;
  if (query.status === 'error' && count === 0) {
    return (
      <RetryNotice
        text={loadFailureText(query.error, failed)}
        onRetry={() => {
          void query.refetch();
        }}
      />
    );
  }
  if (count === 0) return <p className="muted">{emptyText}</p>;
  return (
    <>
      {children}
      {query.isFetchNextPageError && (
        <RetryNotice
          text={loadFailureText(query.error, failed)}
          onRetry={() => {
            void query.fetchNextPage();
          }}
        />
      )}
      {query.hasNextPage && !query.isFetchNextPageError && (
        <button
          type="button"
          className="button"
          disabled={query.isFetchingNextPage}
          onClick={() => {
            void query.fetchNextPage();
          }}
        >
          {query.isFetchingNextPage
            ? strings.library.loading.status
            : strings.library.loadMore.action}
        </button>
      )}
    </>
  );
}
