import type { DownloadEntry, LifecycleState } from '@features/download/core/lifecycle';
import { isFailed } from '@features/download/core/phase';

export type ShownFailure =
  | { readonly kind: 'download'; readonly reason: string }
  | { readonly kind: 'replace' };

export interface ShownDownload extends DownloadEntry {
  readonly failure: ShownFailure | null;
}

export interface FollowedDownloads {
  readonly lifecycle: LifecycleState;
  readonly reasons: Readonly<Record<string, string>>;
}

function failureOf(followed: FollowedDownloads, entry: DownloadEntry): ShownFailure | null {
  if (!isFailed(entry.phase)) return null;
  if (followed.lifecycle.statuses[entry.trackId] === 'ready') return { kind: 'replace' };
  return { kind: 'download', reason: followed.reasons[entry.trackId] ?? '' };
}

export function shownDownloads(followed: FollowedDownloads): readonly ShownDownload[] {
  return Object.values(followed.lifecycle.entries).map((entry) => ({
    ...entry,
    failure: failureOf(followed, entry),
  }));
}
