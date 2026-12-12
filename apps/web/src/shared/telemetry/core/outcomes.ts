import type { FailureKind } from '@shared/failure';
import { failureKindOf } from '@shared/failure';

export type RollbackReason = 'network' | 'server' | 'rejected';
export type PlaylistFailureCode = 'network' | 'validation' | 'not_found' | 'server';

function isNetwork(kind: FailureKind): boolean {
  return kind === 'offline' || kind === 'timeout';
}

export function rollbackReasonOf(error: unknown): RollbackReason {
  const kind = failureKindOf(error);
  if (isNetwork(kind)) return 'network';
  return kind === 'rejected' || kind === 'conflict' || kind === 'limit-reached'
    ? 'rejected'
    : 'server';
}

export function playlistFailureOf(error: unknown): PlaylistFailureCode {
  const kind = failureKindOf(error);
  if (isNetwork(kind)) return 'network';
  if (kind === 'not-found') return 'not_found';
  return kind === 'rejected' ? 'validation' : 'server';
}
