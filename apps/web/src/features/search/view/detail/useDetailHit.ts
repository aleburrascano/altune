import type { Hit, HitSource } from '@features/search/core/hit';
import { resolveHitOptions } from '@features/search/core/queries';
import type { DetailKind } from '@features/search/core/routes';
import { isSearchableQuery } from '@features/search/core/searchQuery';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useAddressQuery } from '@features/search/view/searchBox/useAddressQuery';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { searchPath } from '@shared/routes';
import { failureReason } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useParams } from 'react-router-dom';

const NO_SOURCE: HitSource = { provider: '', externalId: '' };

export type DetailState<T> =
  | { readonly status: 'loading' }
  | { readonly status: 'failed'; readonly text: string; readonly retry: () => void }
  | { readonly status: 'missing'; readonly backTo: string }
  | {
      readonly status: 'ready';
      readonly value: T;
      readonly source: HitSource;
      readonly backTo: string;
    };

export interface AskedDetail<T> {
  readonly isError: boolean;
  readonly error: unknown;
  readonly data: T | null | undefined;
  readonly refetch: () => Promise<unknown>;
}

export function detailStateOf<T>(
  asked: AskedDetail<T>,
  source: HitSource,
  backTo: string,
): DetailState<T> {
  if (asked.isError) {
    return {
      status: 'failed',
      text: strings.search.load.failed({ reason: failureReason(failureKindOf(asked.error)) }),
      retry: () => {
        void asked.refetch();
      },
    };
  }
  if (asked.data === undefined) return { status: 'loading' };
  if (asked.data === null) return { status: 'missing', backTo };
  return { status: 'ready', value: asked.data, source, backTo };
}

export function useSourceInPath(): HitSource | null {
  const { provider, externalId } = useParams();
  if (provider === undefined || externalId === undefined) return null;
  if (provider === '' || externalId === '') return null;
  return { provider, externalId };
}

export function useDetailHit(kind: DetailKind): DetailState<Hit> {
  const { search } = useSearchPorts();
  const query = useAddressQuery();
  const source = useSourceInPath();
  const backTo = searchPath(query);
  const resolved = useQuery({
    ...resolveHitOptions(search, kind, source ?? NO_SOURCE, query),
    enabled: source !== null && isSearchableQuery(query),
  });

  if (source === null || !isSearchableQuery(query)) return { status: 'missing', backTo };
  return detailStateOf(resolved, source, backTo);
}
