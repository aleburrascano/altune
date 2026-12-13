import type { ServerFrame } from '@features/download/core/frames';
import { strings } from '@generated/strings';

const DETAIL_SEPARATOR = ': ';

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

export function failureText(reason: string): string {
  const [code = ''] = reason.split(DETAIL_SEPARATOR, 1);
  switch (code) {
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
    case 'ytdlp_error':
      return strings.download.failure.error.status;
    case 'acquisition_interrupted':
      return strings.download.failure.interrupted.status;
    case 'acquisition_refused':
      return strings.download.failure.refused.status;
    default:
      return strings.download.failure.generic.status;
  }
}
