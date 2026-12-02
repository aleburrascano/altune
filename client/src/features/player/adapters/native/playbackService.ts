import { playerQueue, playbackPort } from '@features/player/core/playerRuntime';
import TrackPlayer, {
  Event,
  type PlaybackErrorEvent,
  type RemoteDuckEvent,
  type RemoteSeekEvent,
} from 'react-native-track-player';

import { shouldRestartOnPrevious } from '@features/player/core/restartOnPrevious';
import {
  parseTrackId,
  type TrackKey,
  trackKey,
  type PlaybackTrack,
  orderedQueueTracks,
} from '@shared/catalog';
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

export async function resetPlaybackForSignOut(): Promise<void> {
  claimSessionReset();
  playerQueue().store.getState().clearQueue();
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

function queueTrackByKey(key: TrackKey): PlaybackTrack | null {
  const s = playerQueue().store.getState();
  return orderedQueueTracks(s).find((t) => trackKey(t) === key) ?? null;
}

function currentQueueTrackKey(): TrackKey | null {
  const current = playerQueue().store.getState().currentTrack();
  return current === null ? null : trackKey(current);
}

function slidePresignWindow(index: number): Promise<void> {
  return reportingQueueFailure(currentQueueTrackKey, 'refreshUpcomingPresign', () =>
    refreshUpcomingPresign(index),
  );
}

async function failedTrackAndKey(): Promise<[PlaybackTrack | null, TrackKey | null]> {
  const key = (await activeNativeTrackId()) ?? null;
  const failed =
    key !== null ? queueTrackByKey(key) : playerQueue().store.getState().currentTrack();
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

async function handlePlaybackError(event: PlaybackErrorEvent): Promise<void> {
  const [failed, failedKey] = await failedTrackAndKey();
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

function reportingRemoteCommand(op: string, run: () => Promise<unknown>): void {
  void reportingQueueFailure(currentQueueTrackKey, op, run);
}

function handleRemoteDuck(data: RemoteDuckEvent): void {
  if (data.permanent) return;
  if (data.paused) {
    reportingRemoteCommand('remoteDuckPause', () => TrackPlayer.pause());
    return;
  }
  if (!hasSignedInUser()) return;
  reportingRemoteCommand('remoteDuckPlay', () => TrackPlayer.play());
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
}

export function createPlaybackService(deps: PlaybackServiceDeps): () => Promise<void> {
  return () => bootPlaybackService(createWidgetSnapshotPublisher(deps.widget), deps.audioReplaced);
}

async function bootPlaybackService(
  startSnapshotPublisher: () => () => void,
  audioReplaced: AudioReplacements,
): Promise<void> {
  audioReplaced.subscribe(evictCachedIfParsable);
  void primeSignedInUser();
  startWidgetCommands({ playPrevious: playPreviousRemotely });
  startSnapshotPublisher();

  TrackPlayer.addEventListener(Event.RemoteDuck, handleRemoteDuck);

  TrackPlayer.addEventListener(Event.RemotePause, () => {
    reportingRemoteCommand('remotePause', () => TrackPlayer.pause());
  });
  TrackPlayer.addEventListener(
    Event.RemotePlay,
    whenSignedIn(() => {
      markPlayRequested('remote');
      reportingRemoteCommand('remotePlay', () => TrackPlayer.play());
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemoteNext,
    whenSignedIn(() => {
      void reportingQueueFailure(currentQueueTrackKey, 'remoteSkipNext', () =>
        withNativeQueue(() => TrackPlayer.skipToNext()),
      );
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemotePrevious,
    whenSignedIn(() => {
      void reportingQueueFailure(currentQueueTrackKey, 'remoteSkipPrevious', playPreviousRemotely);
    }),
  );
  TrackPlayer.addEventListener(
    Event.RemoteSeek,
    whenSignedIn((data: RemoteSeekEvent) => {
      reportingRemoteCommand('remoteSeek', () => TrackPlayer.seekTo(data.position));
    }),
  );

  TrackPlayer.addEventListener(Event.PlaybackState, ({ state }) => {
    notePlaybackState(state);
  });

  TrackPlayer.addEventListener(Event.PlaybackError, (data) => {
    reportingRemoteCommand('handlePlaybackError', () => handlePlaybackError(data));
  });

  TrackPlayer.addEventListener(Event.PlaybackActiveTrackChanged, (data) => {
    if (typeof data.index !== 'number') return;
    if (!shouldApplyActiveIndex(data.index)) return;
    const key = typeof data.track?.id === 'string' ? data.track.id : undefined;
    playerQueue().store.getState().syncCurrentIndex(data.index, key);
    const idx = playerQueue().store.getState().currentIndex;
    void prefetchNext(idx);
    void slidePresignWindow(idx);
  });
}
