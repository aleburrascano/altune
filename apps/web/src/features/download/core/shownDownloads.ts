import type { ErrorReason } from '@features/download/core/errorReason';
import type { LifecycleState, Row, TrackNames } from '@features/download/core/lifecycle';
import { rowsOf } from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';
import { isRunning } from '@features/download/core/phase';
import type { RowRefusal } from '@features/download/core/retry';
import { strings } from '@generated/strings';

const MAX_CARD_ROWS = 3;

export type ShownError =
  | {
      readonly kind: 'download';
      readonly reason: ErrorReason;
      readonly refusal: RowRefusal | null;
    }
  | { readonly kind: 'replace' };

export interface ShownDownload extends TrackNames {
  readonly trackId: string;
  readonly phase: Phase;
  readonly error: ShownError | null;
}

export interface DownloadsState {
  readonly items: readonly ShownDownload[];
  readonly interrupted: boolean;
  readonly now: number;
}

export function shownPhase(row: Row): Phase {
  return row.phase === 'completed' ? 'finishing' : row.phase;
}

function errorOf(row: Row): ShownError | null {
  if (row.phase !== 'failed' && row.phase !== 'retrying') return null;
  if (row.error.kind === 'replace') return row.error;
  return { ...row.error, refusal: row.phase === 'failed' ? row.refusal : null };
}

export function shownDownloads(state: LifecycleState): readonly ShownDownload[] {
  return rowsOf(state).map(([trackId, row]) => ({
    trackId,
    phase: shownPhase(row),
    title: row.title,
    artist: row.artist,
    error: errorOf(row),
  }));
}

export function shownState(
  items: readonly ShownDownload[],
  isCutOff: boolean,
  now: number,
): DownloadsState {
  return { items, interrupted: isCutOff && items.some((item) => isRunning(item.phase)), now };
}

export function refusalsOf(items: readonly ShownDownload[]): readonly RowRefusal[] {
  return items
    .map(({ error }) => (error?.kind === 'download' ? error.refusal : null))
    .filter((refusal) => refusal !== null);
}

export function cardRows(items: readonly ShownDownload[]): readonly ShownDownload[] {
  const unfinished = items.filter((item) => item.phase !== 'done');
  const running = unfinished.filter((item) => item.error === null);
  const failed = unfinished.filter((item) => item.error !== null);
  const rows = unfinished.length === 0 ? items : [...failed, ...running];
  return rows.slice(0, MAX_CARD_ROWS);
}

export function showsReason({ phase, error }: Pick<ShownDownload, 'phase' | 'error'>): boolean {
  if (error === null || phase === 'retrying') return false;
  return error.kind === 'replace' || error.refusal === null;
}

export function errorText(error: ShownError): string {
  return error.kind === 'replace'
    ? strings.download.failure.replace.status
    : reasonText(error.reason);
}

function reasonText(reason: ErrorReason): string {
  switch (reason) {
    case 'no_match_found':
    case 'no_confident_match':
      return strings.download.failure.noMatch.status;
    case 'source_unavailable':
      return strings.download.failure.sourceUnavailable.status;
    case 'download_failed':
      return strings.download.failure.downloadFailed.status;
    case 'storage_failed':
      return strings.download.failure.storageFailed.status;
    case 'acquisition_cancelled':
      return strings.download.failure.cancelled.status;
    case 'acquisition_refused':
      return strings.download.failure.refused.status;
    case 'unknown':
      return strings.download.failure.generic.status;
  }
}
