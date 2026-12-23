import type { ServerFrame } from '@features/download/core/frames';
import type { ShownFailure } from '@features/download/core/shownDownloads';
import { strings } from '@generated/strings';
import type { ACQUIRE_FINISHED_FAILURE_REASON } from '@shared/telemetry';

const DETAIL_SEPARATOR = ': ';

type EventReason = (typeof ACQUIRE_FINISHED_FAILURE_REASON)[number];

export interface FailureNote {
  readonly trackId: string;
  readonly reason: string;
}

export function failureNoteOf(frame: ServerFrame): FailureNote | null {
  if (frame.event !== 'track_acquisition_failed' && frame.event !== 'track_replace_failed') {
    return null;
  }
  const trackId = frame.data.track_id;
  if (typeof trackId !== 'string' || trackId === '') return null;
  const reason = frame.data.reason;
  return { trackId, reason: typeof reason === 'string' ? reason : '' };
}

function codeOf(reason: string): string {
  const [code = ''] = reason.split(DETAIL_SEPARATOR, 1);
  return code;
}

export function eventReasonOf(reason: string | null): EventReason {
  switch (codeOf(reason ?? '')) {
    case 'no_match_found':
      return 'no_source';
    case 'no_confident_match':
      return 'rejected_all_candidates';
    case 'source_unavailable':
      return 'source_blocked';
    case 'storage_failed':
      return 'store_error';
    default:
      return 'other';
  }
}

export function failureText(failure: ShownFailure): string {
  return failure.kind === 'replace'
    ? strings.download.failure.replace.status
    : reasonText(failure.reason);
}

function reasonText(reason: string): string {
  switch (codeOf(reason)) {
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
    default:
      return strings.download.failure.generic.status;
  }
}
