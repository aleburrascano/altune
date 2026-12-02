import { playbackPort } from '@features/player/core/playerRuntime';
import TrackPlayer, {
  Event,
  type PlaybackErrorEvent,
  type RemoteDuckEvent,
  type RemoteSeekEvent,
} from 'react-native-track-player';

import { shouldRestartOnPrevious } from '@features/player/core/restartOnPrevious';
import { parseTrackId, type TrackKey, trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/player/core/queueTypes';
import { primeSignedInUser } from '@shared/auth';
import { hasSignedInUser } from '@shared/session';
import {
  discardPrefetchedAudio,
  evictCached,
  prefetchNext,
} from '@features/player/adapters/native/audioPrefetch';
import { refreshUpcomingPresign } from '@features/player/adapters/native/loadNativeTrack';
import {
  claimRecoveryAttempt,
  resetRecoveryBudget,
} from '@features/player/adapters/native/recoveryBudget';
import { claimSessionReset } from '@features/player/core/loadToken';
import {
  markPlayRequested,
  notePlaybackState,
  resetPlayStartTiming,
} from '@features/player/adapters/native/playStartTiming';
import { startWidgetCommands } from '@features/player/adapters/native/widgetCommands';
import { createWidgetSnapshotPublisher } from '@features/player/adapters/native/widgetSnapshot';
import type { AudioReplacements, WidgetBridge } from '@features/player/ports/ports';
import { withNativeQueue } from '@features/player/adapters/native/nativeQueueLock';
import { shouldApplyActiveIndex } from '@features/player/adapters/native/nativeSyncGuard';
import { activeNativeTrackId } from '@features/player/adapters/native/nativeTrack';
import {
  forgetAllSwaps,
  repairActiveToStreaming,
  wasSwappedToLocal,
} from '@features/player/adapters/native/nativeTrackSwap';
import {
  classifyNativePlaybackError,
  redactedPlaybackFailure,
  redactPlaybackErrorMessage,
} from '@features/player/core/errors';
import { clearPlaybackError, reportPlaybackError } from '@features/player/core/playbackErrorStore';
import {
  recordAudioRecoveryFailure,
  recordPlaybackFailure,
} from '@features/player/core/playbackHealth';
import { progressSecondsToMs } from '@features/player/core/time';
import {
  reportingQueueFailure,
  reportQueueFailure,
} from '@features/player/adapters/native/queueFailureReport';
import { warn } from '@shared/log';

export async function resetPlaybackForSignOut(queue: QueueStoreAccess): Promise<void> {
  claimSessionReset();
  queue.getState().clearQueue();
  clearPlaybackError();
  resetRecoveryBudget();
  resetPlayStartTiming();
  discardPrefetchedAudio();
  await resetNativeQueueForSignOut();
}

function resetNativeQueue(): Promise<void> {
  return withNativeQueue(async () => {
    await TrackPlayer.reset();
    forgetAllSwaps();
  });
}

async function resetNativeQueueForSignOut(): Promise<void> {
  try {
    await resetNativeQueue();
  } catch (err) {
    reportQueueFailure(null, 'signOutReset', err);
    await retryNativeQueueReset();
  }
}

async function retryNativeQueueReset(): Promise<void> {
  try {
    await resetNativeQueue();
  } catch (err) {
    reportQueueFailure(null, 'signOutResetRetry', err);
    throw err;
  }
}

function whenSignedIn<Args extends unknown[]>(handler: (...args: Args) => void) {
  return (...args: Args): void => {
    if (hasSignedInUser()) handler(...args);
  };
}

function queueTrackByKey(queue: QueueStoreAccess, key: TrackKey): PlaybackTrack | null {
  const s = queue.getState();
  return orderedQueueTracks(s).find((t) => trackKey(t) === key) ?? null;
}

function currentQueueTrackKey(queue: QueueStoreAccess): TrackKey | null {
  const current = queue.getState().currentTrack();
  return current === null ? null : trackKey(current);
}

function slidePresignWindow(queue: QueueStoreAccess, index: number): Promise<void> {
  return reportingQueueFailure(
    () => currentQueueTrackKey(queue),
    'refreshUpcomingPresign',
    () => refreshUpcomingPresign(queue, index),
  );
}

async function failedTrackAndKey(
  queue: QueueStoreAccess,
): Promise<[PlaybackTrack | null, TrackKey | null]> {
  const key = (await activeNativeTrackId()) ?? null;
  const failed = key !== null ? queueTrackByKey(queue, key) : queue.getState().currentTrack();
  return [failed, key ?? (failed ? trackKey(failed) : null)];
}

function recordNativeFailure(event: PlaybackErrorEvent, failedKey: TrackKey | null): void {
  const { code, message } = event;
  const kind = classifyNativePlaybackError(code ?? '', message ?? '');
  recordPlaybackFailure(kind);
  if (kind === 'unknown') warnUnmappedPlaybackError(event, failedKey);
  if (failedKey !== null) reportPlaybackError(failedKey, kind, message || 'Playback failed');
}

async function recoverFailedTrack(failed: PlaybackTrack | null): Promise<void> {
  if (!failed || failed.source.kind !== 'library') return;
  if (!claimRecoveryAttempt(trackKey(failed), Date.now())) return;
  if (wasSwappedToLocal(failed.source.trackId)) {
    await repairActiveToStreaming(failed);
    return;
  }
  await playbackPort().recoverAudio(failed.source.trackId).catch(warnAudioRecoveryFailed);
}

async function handlePlaybackError(
  queue: QueueStoreAccess,
  event: PlaybackErrorEvent,
): Promise<void> {
  const [failed, failedKey] = await failedTrackAndKey(queue);
  recordNativeFailure(event, failedKey);
  await recoverFailedTrack(failed);
}

function warnUnmappedPlaybackError(
  { code, message }: PlaybackErrorEvent,
  failedKey: TrackKey | null,
): void {
  warn('[playback] unmapped native error', {
    code: redactPlaybackErrorMessage(code ?? ''),
    trackKey: failedKey && redactPlaybackErrorMessage(failedKey),
    error: redactPlaybackErrorMessage(message ?? ''),
  });
}

function warnAudioRecoveryFailed(err: unknown): void {
  warn('[playback] audio recovery failed', { error: redactedPlaybackFailure(err) });
  recordAudioRecoveryFailure();
}

function reportingRemoteCommand(
  queue: QueueStoreAccess,
  op: string,
  run: () => Promise<unknown>,
): void {
  void reportingQueueFailure(() => currentQueueTrackKey(queue), op, run);
}

function handleRemoteDuck(queue: QueueStoreAccess, duck: RemoteDuckEvent): void {
  if (duck.permanent) return;
  if (duck.paused) {
    reportingRemoteCommand(queue, 'remoteDuckPause', () => TrackPlayer.pause());
    return;
  }
  if (!hasSignedInUser()) return;
  reportingRemoteCommand(queue, 'remoteDuckPlay', () => TrackPlayer.play());
}

async function playPreviousRemotely(): Promise<void> {
  const { position } = await TrackPlayer.getProgress();
  if (shouldRestartOnPrevious(progressSecondsToMs(position))) {
    await TrackPlayer.seekTo(0);
    return;
  }
  await withNativeQueue(() => TrackPlayer.skipToPrevious());
}

function evictCachedIfParsable(trackId: string): void {
  const parsed = parseTrackId(trackId);
  if (parsed.ok) evictCached(parsed.value);
}

interface PlaybackServiceDeps {
  widget: WidgetBridge;
  audioReplaced: AudioReplacements;
  queue: QueueStoreAccess;
}

export function createPlaybackService(deps: PlaybackServiceDeps): () => Promise<void> {
  return () =>
    bootPlaybackService(
      createWidgetSnapshotPublisher(deps.widget, deps.queue),
      deps.audioReplaced,
      deps.queue,
    );
}

async function bootPlaybackService(
  startSnapshotPublisher: () => () => void,
  audioReplaced: AudioReplacements,
  queue: QueueStoreAccess,
): Promise<void> {
  audioReplaced.subscribe(evictCachedIfParsable);
  void primeSignedInUser();
  startWidgetCommands(queue, { playPrevious: playPreviousRemotely });
  startSnapshotPublisher();

  TrackPlayer.addEventListener(Event.RemoteDuck, (data) => handleRemoteDuck(queue, data));

  TrackPlayer.addEventListener(Event.RemotePause, () => {
    reportingRemoteCommand(queue, 'remotePause', () => TrackPlayer.pause());
  });
  TrackPlayer.addEventListener(
    Event.RemotePlay,
    whenSignedIn(() => {
      markPlayRequested('remote');
      reportingRemoteCommand(queue, 'remotePlay', () => TrackPlayer.play());
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemoteNext,
    whenSignedIn(() => {
      void reportingQueueFailure(
        () => currentQueueTrackKey(queue),
        'remoteSkipNext',
        () => withNativeQueue(() => TrackPlayer.skipToNext()),
      );
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemotePrevious,
    whenSignedIn(() => {
      void reportingQueueFailure(
        () => currentQueueTrackKey(queue),
        'remoteSkipPrevious',
        playPreviousRemotely,
      );
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemoteSeek,
    whenSignedIn((data: RemoteSeekEvent) => {
      reportingRemoteCommand(queue, 'remoteSeek', () => TrackPlayer.seekTo(data.position));
    }),
  );

  TrackPlayer.addEventListener(Event.PlaybackState, ({ state }) => {
    notePlaybackState(state);
  });

  TrackPlayer.addEventListener(Event.PlaybackError, (data) => {
    reportingRemoteCommand(queue, 'handlePlaybackError', () => handlePlaybackError(queue, data));
  });

  TrackPlayer.addEventListener(Event.PlaybackActiveTrackChanged, (data) => {
    if (typeof data.index !== 'number') return;
    if (!shouldApplyActiveIndex(data.index)) return;
    const key = typeof data.track?.id === 'string' ? data.track.id : undefined;
    queue.getState().syncCurrentIndex(data.index, key);
    const idx = queue.getState().currentIndex;
    void prefetchNext(queue, idx);
    void slidePresignWindow(queue, idx);
  });
}
