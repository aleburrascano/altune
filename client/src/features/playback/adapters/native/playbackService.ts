import TrackPlayer, {
  Event,
  type PlaybackErrorEvent,
  type RemoteDuckEvent,
  type RemoteSeekEvent,
} from 'react-native-track-player';

import { shouldRestartOnPrevious } from '@features/playback/core/restartOnPrevious';
import { type TrackKey, trackKey, type PlaybackTrack } from '@shared/catalog';
import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import {
  applyQueuePlan,
  currentQueueTrack,
  queueTrackAt,
  syncQueueIndex,
} from '@features/playback/adapters/native/queuePlan';
import { primeSignedInUser } from '@shared/auth';
import { wallNow } from '@shared/timing';
import {
  discardPrefetchedAudio,
  evictCached,
  prefetchNext,
} from '@features/playback/adapters/native/audioPrefetch';
import { refreshUpcomingPresign } from '@features/playback/adapters/native/loadNativeTrack';
import { startWidgetCommands } from '@features/playback/adapters/native/widgetCommands';
import { createWidgetSnapshotPublisher } from '@features/playback/adapters/native/widgetSnapshot';
import type { AudioReplacements, WidgetBridge } from '@features/playback/ports/ports';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { activeNativeTrackId } from '@features/playback/adapters/native/nativeTrack';
import { repairActiveToStreaming } from '@features/playback/adapters/native/nativeTrackSwap';
import {
  classifyNativePlaybackError,
  redactedPlaybackFailure,
  redactPlaybackErrorMessage,
} from '@features/playback/core/errors';
import {
  clearPlaybackError,
  reportPlaybackError,
} from '@features/playback/core/playbackErrorStore';
import {
  recordAudioRecoveryFailure,
  recordPlaybackFailure,
  type PlaybackHealth,
} from '@features/playback/core/playbackHealth';
import { progressSecondsToMs } from '@features/playback/core/time';
import {
  reportingQueueFailure,
  reportQueueFailure,
} from '@features/playback/adapters/native/queueFailureReport';
import { warn } from '@shared/log';

export async function resetPlaybackForSignOut(
  session: NativeSession,
  queue: QueueStoreAccess,
): Promise<void> {
  const { loadTokens, playStart, recoveryBudget, stores } = session;
  loadTokens.invalidate();
  applyQueuePlan(queue, [{ kind: 'clear' }]);
  clearPlaybackError(stores.error);
  recoveryBudget.reset();
  playStart.reset();
  discardPrefetchedAudio(session);
  await resetNativeQueueForSignOut(session);
}

function resetNativeQueue(session: NativeSession): Promise<void> {
  const { queueLock, swaps } = session;
  return queueLock.run(async () => {
    await TrackPlayer.reset();
    swaps.clear();
  });
}

async function resetNativeQueueForSignOut(session: NativeSession): Promise<void> {
  const { stores } = session;
  try {
    await resetNativeQueue(session);
  } catch (err) {
    reportQueueFailure(stores, null, 'signOutReset', err);
    await retryNativeQueueReset(session);
  }
}

async function retryNativeQueueReset(session: NativeSession): Promise<void> {
  const { stores } = session;
  try {
    await resetNativeQueue(session);
  } catch (err) {
    reportQueueFailure(stores, null, 'signOutResetRetry', err);
    throw err;
  }
}

function whenSignedIn<Args extends unknown[]>(
  session: NativeSession,
  whenSignedInDo: (...args: Args) => void,
) {
  return (...args: Args): void => {
    if (session.lifecycle.hasSignedInUser()) whenSignedInDo(...args);
  };
}

function currentQueueTrackKey(queue: QueueStoreAccess): TrackKey | null {
  const current = currentQueueTrack(queue);
  return current === null ? null : trackKey(current);
}

function slidePresignWindow(
  session: NativeSession,
  queue: QueueStoreAccess,
  index: number,
): Promise<void> {
  const { stores } = session;
  return reportingQueueFailure(
    stores,
    () => currentQueueTrackKey(queue),
    'refreshUpcomingPresign',
    () => refreshUpcomingPresign(session, queue, index),
  );
}

async function failedTrackAndKey(
  queue: QueueStoreAccess,
): Promise<[PlaybackTrack | null, TrackKey | null]> {
  const key = (await activeNativeTrackId()) ?? null;
  const failed = key !== null ? queueTrackAt(queue, key) : currentQueueTrack(queue);
  return [failed, key ?? (failed ? trackKey(failed) : null)];
}

function textOrEmpty(value: unknown): string {
  return typeof value === 'string' ? value : '';
}

function recordNativeFailure(
  session: NativeSession,
  event: PlaybackErrorEvent,
  failedKey: TrackKey | null,
): void {
  const { stores } = session;
  const { code, message } = event;
  const kind = classifyNativePlaybackError(textOrEmpty(code), textOrEmpty(message));
  recordPlaybackFailure(stores.health, kind);
  if (kind === 'unknown') warnUnmappedPlaybackError(event, failedKey);
  if (failedKey !== null) {
    reportPlaybackError(stores.error, failedKey, kind, message || 'Playback failed');
  }
}

async function recoverFailedTrack(
  session: NativeSession,
  failed: PlaybackTrack | null,
): Promise<void> {
  const { port, recoveryBudget, stores, swaps } = session;
  if (!failed || failed.source.kind !== 'library') return;
  if (!recoveryBudget.claim(trackKey(failed), wallNow())) return;
  if (swaps.has(failed.source.trackId)) {
    await repairActiveToStreaming(session, failed);
    return;
  }
  await port
    .recoverAudio(failed.source.trackId)
    .catch((err: unknown) => warnAudioRecoveryFailed(stores.health, err));
}

async function handlePlaybackError(
  session: NativeSession,
  queue: QueueStoreAccess,
  event: PlaybackErrorEvent,
): Promise<void> {
  const [failed, failedKey] = await failedTrackAndKey(queue);
  recordNativeFailure(session, event, failedKey);
  await recoverFailedTrack(session, failed);
}

function warnUnmappedPlaybackError(
  { code, message }: PlaybackErrorEvent,
  failedKey: TrackKey | null,
): void {
  warn('[playback] unmapped native error', {
    code: redactPlaybackErrorMessage(textOrEmpty(code)),
    trackKey: failedKey && redactPlaybackErrorMessage(failedKey),
    error: redactPlaybackErrorMessage(textOrEmpty(message)),
  });
}

function warnAudioRecoveryFailed(health: PlaybackHealth, err: unknown): void {
  warn('[playback] audio recovery failed', { error: redactedPlaybackFailure(err) });
  recordAudioRecoveryFailure(health);
}

function reportingRemoteCommand(
  session: NativeSession,
  queue: QueueStoreAccess,
  op: string,
  run: () => Promise<unknown>,
): void {
  const { stores } = session;
  void reportingQueueFailure(stores, () => currentQueueTrackKey(queue), op, run);
}

function handleRemoteDuck(
  session: NativeSession,
  queue: QueueStoreAccess,
  duck: RemoteDuckEvent,
): void {
  if (duck.permanent) return;
  if (duck.paused) {
    reportingRemoteCommand(session, queue, 'remoteDuckPause', () => TrackPlayer.pause());
    return;
  }
  if (!session.lifecycle.hasSignedInUser()) return;
  reportingRemoteCommand(session, queue, 'remoteDuckPlay', () => TrackPlayer.play());
}

async function playPreviousRemotely(session: NativeSession): Promise<void> {
  const { queueLock } = session;
  const { position } = await TrackPlayer.getProgress();
  if (shouldRestartOnPrevious(progressSecondsToMs(position))) {
    await TrackPlayer.seekTo(0);
    return;
  }
  await queueLock.run(() => TrackPlayer.skipToPrevious());
}

interface PlaybackServiceDeps {
  session: NativeSession;
  widget: WidgetBridge;
  audioReplaced: AudioReplacements;
  queue: QueueStoreAccess;
}

export function createPlaybackService(deps: PlaybackServiceDeps): () => Promise<void> {
  return () =>
    bootPlaybackService(
      deps.session,
      createWidgetSnapshotPublisher(deps.widget, deps.queue, deps.session.lifecycle),
      deps.audioReplaced,
      deps.queue,
    );
}

async function bootPlaybackService(
  session: NativeSession,
  startSnapshotPublisher: () => () => void,
  audioReplaced: AudioReplacements,
  queue: QueueStoreAccess,
): Promise<void> {
  const { playStart, queueLock, stores, syncGuard } = session;
  audioReplaced.subscribe((trackId) => evictCached(session, trackId));
  void primeSignedInUser(session.authSource, session.lifecycle);
  startWidgetCommands(session, queue, { playPrevious: () => playPreviousRemotely(session) });
  startSnapshotPublisher();

  TrackPlayer.addEventListener(Event.RemoteDuck, (data) => handleRemoteDuck(session, queue, data));

  TrackPlayer.addEventListener(Event.RemotePause, () => {
    reportingRemoteCommand(session, queue, 'remotePause', () => TrackPlayer.pause());
  });
  TrackPlayer.addEventListener(
    Event.RemotePlay,
    whenSignedIn(session, () => {
      playStart.markPlayRequested('remote');
      reportingRemoteCommand(session, queue, 'remotePlay', () => TrackPlayer.play());
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemoteNext,
    whenSignedIn(session, () => {
      void reportingQueueFailure(
        stores,
        () => currentQueueTrackKey(queue),
        'remoteSkipNext',
        () => queueLock.run(() => TrackPlayer.skipToNext()),
      );
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemotePrevious,
    whenSignedIn(session, () => {
      void reportingQueueFailure(
        stores,
        () => currentQueueTrackKey(queue),
        'remoteSkipPrevious',
        () => playPreviousRemotely(session),
      );
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemoteSeek,
    whenSignedIn(session, (data: RemoteSeekEvent) => {
      reportingRemoteCommand(session, queue, 'remoteSeek', () => TrackPlayer.seekTo(data.position));
    }),
  );

  TrackPlayer.addEventListener(Event.PlaybackState, ({ state }) => {
    playStart.notePlaybackState(state);
  });

  TrackPlayer.addEventListener(Event.PlaybackError, (data) => {
    reportingRemoteCommand(session, queue, 'handlePlaybackError', () =>
      handlePlaybackError(session, queue, data),
    );
  });

  TrackPlayer.addEventListener(Event.PlaybackActiveTrackChanged, (data) => {
    if (typeof data.index !== 'number') return;
    if (!syncGuard.shouldApplyActiveIndex(data.index)) return;
    const key = typeof data.track?.id === 'string' ? data.track.id : undefined;
    const idx = syncQueueIndex(queue, data.index, key);
    void prefetchNext(session, queue, idx);
    void slidePresignWindow(session, queue, idx);
  });
}
