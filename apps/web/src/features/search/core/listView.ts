import type { Hit } from '@features/search/core/hit';
import { failureText, providerName } from '@features/search/core/providers';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { failureReason } from '@shared/ui';

export type ProviderOutcome = 'ok' | 'pending' | 'failed';

export type ContentFailure =
  | 'unserved'
  | 'timeout'
  | 'rate_limited'
  | 'circuit_open'
  | 'error'
  | 'unknown';

export interface HitList {
  readonly items: readonly Hit[];
  readonly outcome: ProviderOutcome;
  readonly failure: ContentFailure | null;
  readonly partial: boolean;
  readonly provider: string | null;
}

export interface ArtistContent {
  readonly topTracks: HitList;
  readonly albums: HitList;
}

export interface ItemsView {
  readonly kind: 'items';
  readonly items: readonly Hit[];
  readonly partial: boolean;
  readonly provider: string | null;
}

export type ListView =
  | { readonly kind: 'loading' }
  | { readonly kind: 'error'; readonly text: string }
  | { readonly kind: 'pending' }
  | { readonly kind: 'failed'; readonly text: string }
  | { readonly kind: 'empty'; readonly why: string | null }
  | ItemsView;

export function groupView(items: readonly Hit[]): ItemsView {
  return { kind: 'items', items, partial: false, provider: null };
}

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
      return {
        kind: 'failed',
        text: failureText(list.failure) ?? strings.search.list.source.failed,
      };
    case 'ok':
      return { kind: 'empty', why: failureText(list.failure) };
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
  if (list.items.length === 0) return emptyView(list);
  return {
    kind: 'items',
    items: list.items,
    partial: list.partial,
    provider: list.provider === null ? null : providerName(list.provider),
  };
}
