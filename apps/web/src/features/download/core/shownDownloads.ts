import type { DownloadEntry, LifecycleState } from '@features/download/core/lifecycle';
import { isFailed } from '@features/download/core/phase';

export interface ShownFailure {
  readonly reason: string;
}

export interface ShownDownload extends DownloadEntry {
  readonly failure: ShownFailure | null;
}

export interface FollowedDownloads {
  readonly lifecycle: LifecycleState;
  readonly reasons: Readonly<Record<string, string>>;
}

function failureOf(followed: FollowedDownloads, entry: DownloadEntry): ShownFailure | null {
  if (!isFailed(entry.phase)) return null;
  return { reason: followed.reasons[entry.trackId] ?? '' };
}

export function shownDownloads(followed: FollowedDownloads): readonly ShownDownload[] {
  return Object.values(followed.lifecycle.entries).map((entry) => ({
    ...entry,
    failure: failureOf(followed, entry),
  }));
}
