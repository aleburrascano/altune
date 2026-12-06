import type { ReactNode } from 'react';
import { failureKindOf } from '@shared/failure';
import { Loading, RetryNotice, failureText } from '@shared/ui';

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
  noun: string;
  emptyText: string;
  children: ReactNode;
}

function loadFailureText(error: unknown, noun: string): string {
  return failureText(`load your ${noun}`, failureKindOf(error));
}

export function PagedBody({ query, count, noun, emptyText, children }: PagedBodyProps) {
  if (query.status === 'pending') return <Loading label={`Loading your ${noun}…`} />;
  if (query.status === 'error' && count === 0) {
    return (
      <RetryNotice
        text={loadFailureText(query.error, noun)}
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
          text={loadFailureText(query.error, noun)}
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
          {query.isFetchingNextPage ? 'Loading…' : 'Load more'}
        </button>
      )}
    </>
  );
}
