import type { DownloadEntry, LifecycleState } from '@features/download/core/lifecycle';
import { isFailed } from '@features/download/core/phase';
import type { RetryRefusal } from '@features/download/core/retry';

const MAX_CARD_ROWS = 3;

export type ShownFailure =
  | {
      readonly kind: 'download';
      readonly reason: string;
      readonly refusal: RetryRefusal | null;
    }
  | { readonly kind: 'replace' };

export interface ShownDownload extends DownloadEntry {
  readonly failure: ShownFailure | null;
}

export interface FollowedDownloads {
  readonly lifecycle: LifecycleState;
  readonly reasons: Readonly<Record<string, string>>;
  readonly refusals: Readonly<Record<string, RetryRefusal>>;
}

function failureOf(followed: FollowedDownloads, entry: DownloadEntry): ShownFailure | null {
  if (!isFailed(entry.phase)) return null;
  if (followed.lifecycle.statuses[entry.trackId] === 'ready') return { kind: 'replace' };
  return {
    kind: 'download',
    reason: followed.reasons[entry.trackId] ?? '',
    refusal: followed.refusals[entry.trackId] ?? null,
  };
}

export function shownDownloads(followed: FollowedDownloads): readonly ShownDownload[] {
  return Object.values(followed.lifecycle.entries).map((entry) => ({
    ...entry,
    failure: failureOf(followed, entry),
  }));
}

export function cardRows(items: readonly ShownDownload[]): readonly ShownDownload[] {
  const unfinished = items.filter((item) => item.phase !== 'done');
  const running = unfinished.filter((item) => item.failure === null);
  const failed = unfinished.filter((item) => item.failure !== null);
  return [...failed, ...running].slice(0, MAX_CARD_ROWS);
}
