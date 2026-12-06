import { useQuery } from '@tanstack/react-query';
import { useParams, useSearchParams } from 'react-router-dom';
import { failureKindOf } from '@shared/failure';
import { failureText } from '@features/search/core/failureText';
import type { Hit, HitSource } from '@features/search/core/hit';
import { resolveHitOptions } from '@features/search/core/queries';
import { QUERY_PARAM, searchPath } from '@features/search/core/routes';
import type { DetailKind } from '@features/search/core/routes';
import { isSearchableQuery } from '@features/search/core/searchQuery';
import { useSearchPorts } from '@features/search/view/SearchProvider';

const NO_SOURCE: HitSource = { provider: '', externalId: '' };

export type DetailState =
  | { readonly status: 'loading' }
  | { readonly status: 'failed'; readonly text: string; readonly retry: () => void }
  | { readonly status: 'missing'; readonly backTo: string }
  | {
      readonly status: 'ready';
      readonly hit: Hit;
      readonly source: HitSource;
      readonly backTo: string;
    };

function sourceFromPath(provider: string | undefined, externalId: string | undefined) {
  if (provider === undefined || externalId === undefined) return null;
  if (provider === '' || externalId === '') return null;
  return { provider, externalId };
}

export function useDetailHit(kind: DetailKind): DetailState {
  const { search } = useSearchPorts();
  const { provider, externalId } = useParams();
  const [params] = useSearchParams();
  const query = params.get(QUERY_PARAM) ?? '';
  const source = sourceFromPath(provider, externalId);
  const backTo = searchPath(query);
  const resolved = useQuery({
    ...resolveHitOptions(search, kind, source ?? NO_SOURCE, query),
    enabled: source !== null && isSearchableQuery(query),
  });

  if (source === null || !isSearchableQuery(query)) return { status: 'missing', backTo };
  if (resolved.isError) {
    return {
      status: 'failed',
      text: failureText('load', failureKindOf(resolved.error)),
      retry: () => {
        void resolved.refetch();
      },
    };
  }
  if (resolved.data === undefined) return { status: 'loading' };
  if (resolved.data === null) return { status: 'missing', backTo };
  return { status: 'ready', hit: resolved.data, source, backTo };
}
