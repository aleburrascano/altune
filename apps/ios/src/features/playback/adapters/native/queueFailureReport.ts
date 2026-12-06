import type { PlaybackErrorKind, TrackKey } from '@shared/catalog';

import { NativeQueueTimeoutError } from '@features/playback/adapters/native/nativeQueueLock';
import {
  reportPlaybackError,
  type PlaybackFailureSinks,
} from '@features/playback/core/playbackErrorStore';
import { recordPlaybackFailure } from '@features/playback/core/playbackHealth';
import { warnPlayback } from '@features/playback/core/errors';

type NativeQueueFailureKind = 'transient' | 'permanent';

const INDEX_OUT_OF_BOUNDS_CODE = 'index_out_of_bounds';

const PERMANENT_NATIVE_CODES: ReadonlySet<string> = new Set([
  INDEX_OUT_OF_BOUNDS_CODE,
  'no_current_item',
  'player_not_initialized',
  'invalid_track_object',
]);

const QUEUE_UPDATE_FAILED_MESSAGE = "Couldn't update the queue. Tap retry to resync.";
const QUEUE_OUT_OF_SYNC_MESSAGE = 'The queue fell out of sync. Tap retry to reload it.';

const QUEUE_FAILURE_REPORT: Record<
  NativeQueueFailureKind,
  { errorKind: PlaybackErrorKind; message: string }
> = {
  permanent: { errorKind: 'queue_out_of_sync', message: QUEUE_OUT_OF_SYNC_MESSAGE },
  transient: { errorKind: 'queue_update_failed', message: QUEUE_UPDATE_FAILED_MESSAGE },
};

export function isIndexOutOfBounds(err: unknown): boolean {
  return nativeErrorCode(err) === INDEX_OUT_OF_BOUNDS_CODE;
}

function nativeErrorCode(err: unknown): string | null {
  if (typeof err !== 'object' || err === null || !('code' in err)) return null;
  return typeof err.code === 'string' ? err.code : null;
}

function classifyNativeQueueFailure(err: unknown): NativeQueueFailureKind {
  if (err instanceof NativeQueueTimeoutError) return 'transient';
  const code = nativeErrorCode(err);
  return code !== null && PERMANENT_NATIVE_CODES.has(code) ? 'permanent' : 'transient';
}

function warnQueueMutationFailed(op: string, kind: NativeQueueFailureKind, err: unknown): void {
  warnPlayback('native queue mutation failed', { op, kind, code: nativeErrorCode(err) }, err);
}

export function reportQueueFailure(
  sinks: PlaybackFailureSinks,
  key: TrackKey | null,
  op: string,
  err: unknown,
): void {
  const kind = classifyNativeQueueFailure(err);
  const { errorKind, message } = QUEUE_FAILURE_REPORT[kind];
  warnQueueMutationFailed(op, kind, err);
  recordPlaybackFailure(sinks.health, errorKind);
  if (key === null) return;
  reportPlaybackError(sinks.error, key, errorKind, message);
}

function reportUnlessSupersededByLoad(
  sinks: PlaybackFailureSinks,
  keyAtCall: TrackKey | null,
  currentKey: TrackKey | null,
  op: string,
  err: unknown,
): void {
  const isStillCurrent = keyAtCall !== null && keyAtCall === currentKey;
  reportQueueFailure(sinks, isStillCurrent ? keyAtCall : null, op, err);
}

async function runRoutingRejection(
  run: () => Promise<unknown>,
  onRejection: (err: unknown) => void,
): Promise<void> {
  try {
    await run();
  } catch (err) {
    onRejection(err);
  }
}

export function reportingQueueFailure(
  sinks: PlaybackFailureSinks,
  getKey: () => TrackKey | null,
  op: string,
  run: () => Promise<unknown>,
): Promise<void> {
  const keyAtCall = getKey();
  return runRoutingRejection(run, (err) =>
    reportUnlessSupersededByLoad(sinks, keyAtCall, getKey(), op, err),
  );
}
