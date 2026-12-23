import type { ACQUIRE_FINISHED_FAILURE_REASON } from '@shared/telemetry';

const DETAIL_SEPARATOR = ': ';
const KNOWN_REASONS = [
  'no_match_found',
  'no_confident_match',
  'source_unavailable',
  'download_failed',
  'storage_failed',
  'acquisition_cancelled',
  'acquisition_refused',
] as const;

export type ErrorReason = (typeof KNOWN_REASONS)[number] | 'unknown';

type EventReason = (typeof ACQUIRE_FINISHED_FAILURE_REASON)[number];

export function errorReasonOf(sent: unknown): ErrorReason {
  if (typeof sent !== 'string') return 'unknown';
  const [code] = sent.split(DETAIL_SEPARATOR, 1);
  return KNOWN_REASONS.find((known) => known === code) ?? 'unknown';
}

export function eventReasonOf(reason: ErrorReason): EventReason {
  switch (reason) {
    case 'no_match_found':
      return 'no_source';
    case 'no_confident_match':
      return 'rejected_all_candidates';
    case 'source_unavailable':
      return 'source_blocked';
    case 'storage_failed':
      return 'store_error';
    case 'download_failed':
    case 'acquisition_cancelled':
    case 'acquisition_refused':
    case 'unknown':
      return 'other';
  }
}
