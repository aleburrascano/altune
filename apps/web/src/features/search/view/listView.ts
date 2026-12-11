import type { Hit, HitList } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { failureReason } from '@shared/ui';

export type ListView =
  | { readonly kind: 'loading' }
  | { readonly kind: 'error'; readonly text: string }
  | { readonly kind: 'pending' }
  | { readonly kind: 'failed' }
  | { readonly kind: 'empty' }
  | { readonly kind: 'items'; readonly items: readonly Hit[] };

export interface ListInput {
  readonly status: 'pending' | 'error' | 'success';
  readonly list: HitList | undefined;
  readonly error: unknown;
}

function emptyView(list: HitList): ListView {
  switch (list.outcome) {
    case 'pending':
      return { kind: 'pending' };
    case 'failed':
      return { kind: 'failed' };
    case 'ok':
      return { kind: 'empty' };
  }
}

export function listViewOf({ status, list, error }: ListInput): ListView {
  if (status === 'error') {
    return {
      kind: 'error',
      text: strings.search.load.failed({ reason: failureReason(failureKindOf(error)) }),
    };
  }
  if (list === undefined) return { kind: 'loading' };
  return list.items.length > 0 ? { kind: 'items', items: list.items } : emptyView(list);
}
