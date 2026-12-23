import type { ErrorReason } from '@features/download/core/errorReason';
import type { LifecycleState, Row, TrackNames } from '@features/download/core/lifecycle';
import { rowsOf } from '@features/download/core/lifecycle';
import type { Unlisted } from '@features/download/core/partList';
import type { InFlightPhase, Phase } from '@features/download/core/phase';
import { isRunning } from '@features/download/core/phase';
import type { RowRefusal } from '@features/download/core/retry';
import { isSongGone } from '@features/download/core/retry';
import { strings } from '@generated/strings';

const MAX_CARD_ROWS = 3;
const CLEAR_FAILED_FROM = 2;

export type ShownError =
  | {
      readonly kind: 'download';
      readonly reason: ErrorReason;
      readonly refusal: RowRefusal | null;
    }
  | { readonly kind: 'replace' };

type ProgressPhase = InFlightPhase | 'done';

interface ShownTrack extends TrackNames {
  readonly trackId: string;
}

interface ShownProgress extends ShownTrack {
  readonly phase: ProgressPhase;
  readonly error: null;
}

interface ShownFailed extends ShownTrack {
  readonly phase: 'failed' | 'retrying';
  readonly error: ShownError;
}

export type ShownDownload = ShownProgress | ShownFailed;

export interface DownloadsState {
  readonly items: readonly ShownDownload[];
  readonly interrupted: boolean;
  readonly hasMore: boolean;
  readonly hasUnshown: boolean;
  readonly now: number;
}

function shownProgress(phase: ProgressPhase | 'completed'): ProgressPhase {
  return phase === 'completed' ? 'finishing' : phase;
}

export function shownPhase({ phase }: Row): Phase {
  return phase === 'failed' || phase === 'retrying' ? phase : shownProgress(phase);
}

function shownDownload(trackId: string, row: Row): ShownDownload {
  const track = { trackId, title: row.title, artist: row.artist };
  switch (row.phase) {
    case 'failed':
    case 'retrying': {
      const refusal = row.phase === 'failed' ? row.refusal : null;
      const error = row.error.kind === 'replace' ? row.error : { ...row.error, refusal };
      return { ...track, phase: row.phase, error };
    }
    case 'completed':
    case 'finding':
    case 'downloading':
    case 'finishing':
    case 'done':
      return { ...track, phase: shownProgress(row.phase), error: null };
  }
}

export function shownDownloads(state: LifecycleState): readonly ShownDownload[] {
  return rowsOf(state).map(([trackId, row]) => shownDownload(trackId, row));
}

export function shownState(
  items: readonly ShownDownload[],
  isCutOff: boolean,
  now: number,
  unlisted: Unlisted = 'none',
): DownloadsState {
  const isAnyRunning = items.some((item) => isRunning(item.phase));
  return {
    items,
    interrupted: isCutOff && isAnyRunning,
    hasMore: unlisted !== 'none' && isAnyRunning,
    hasUnshown: unlisted === 'unshown' && isAnyRunning,
    now,
  };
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

export function offersClearFailed(items: readonly ShownDownload[]): boolean {
  return items.filter(({ phase }) => phase === 'failed').length >= CLEAR_FAILED_FROM;
}

export function offersRetry({ error }: Pick<ShownDownload, 'error'>): boolean {
  if (error?.kind !== 'download') return false;
  return error.refusal === null || !isSongGone(error.refusal);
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
