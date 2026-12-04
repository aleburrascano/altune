import TrackPlayer from 'react-native-track-player';

import type {
  PlaybackControls,
  NativePlaybackActions,
  SetDisplayedTrack,
} from '@features/playback/ports/ports';
import { type TrackKey, trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';

import {
  appendNativeTrack,
  clearNativeQueue,
  insertNativeTrackNext,
  loadNativeQueue,
  loadNativeTrack,
} from '@features/playback/adapters/native/loadNativeTrack';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { reorderUpcomingNative } from '@features/playback/adapters/native/rebuildNativeTail';
import { msToSeconds } from '@features/playback/core/time';
import { clearPlaybackError, reportLoadFailure } from '@features/playback/core/playbackErrorStore';
import {
  isIndexOutOfBounds,
  reportingQueueFailure,
} from '@features/playback/adapters/native/queueFailureReport';
import { redactedPlaybackFailure, warnPlayback } from '@features/playback/core/errors';
import { warn } from '@shared/log';

interface PlaybackMemory {
  lastPlayedTrack: PlaybackTrack | null;
  isPlaying: boolean;
}

export async function ignoringNativeRejection(op: () => Promise<unknown>): Promise<void> {
  try {
    await op();
  } catch (err) {
    warn('[playback] native command failed', redactedPlaybackFailure(err));
  }
}

type LoadCommands = Pick<PlaybackControls, 'play' | 'startQueue' | 'retry'>;

function createLoadCommands(
  session: NativeSession,
  queue: QueueStoreAccess,
  setTrack: SetDisplayedTrack,
  memory: PlaybackMemory,
): LoadCommands {
  const { playStart, stores } = session;

  async function startQueue(
    orderedTracks: Parameters<PlaybackControls['startQueue']>[0],
    startIndex: number,
    options?: Parameters<PlaybackControls['startQueue']>[2],
  ): Promise<void> {
    playStart.markPlayRequested('queue');
    clearPlaybackError(stores.error);
    try {
      await loadNativeQueue(session, orderedTracks, startIndex, options);
    } catch (err) {
      const failed = orderedTracks[startIndex];
      if (failed) reportLoadFailure(stores, failed, err);
    }
  }

  const play: PlaybackControls['play'] = async (newTrack) => {
    playStart.markPlayRequested('play');
    clearPlaybackError(stores.error);
    setTrack(newTrack);
    memory.lastPlayedTrack = newTrack;
    queue.getState().clearQueue();

    try {
      await loadNativeTrack(session, newTrack);
    } catch (err) {
      reportLoadFailure(stores, newTrack, err);
    }
  };

  const retry: PlaybackControls['retry'] = () => {
    clearPlaybackError(stores.error);
    const state = queue.getState();
    if (state.currentTrack()) {
      void startQueue(orderedQueueTracks(state), state.currentIndex);
      return;
    }
    const trackToRetry = memory.lastPlayedTrack;
    if (trackToRetry) void play(trackToRetry);
  };

  return { play, startQueue, retry };
}

type QueueCommands = Pick<
  PlaybackControls,
  | 'reorderUpcoming'
  | 'appendToQueue'
  | 'insertNext'
  | 'skipToQueueIndex'
  | 'skipNext'
  | 'skipPrevious'
  | 'removeQueueIndex'
>;

function displayedKey(queue: QueueStoreAccess, memory: PlaybackMemory): TrackKey | null {
  const displayed = queue.getState().currentTrack() ?? memory.lastPlayedTrack;
  return displayed ? trackKey(displayed) : null;
}

function skipToIndexAndPlay(session: NativeSession, index: number): Promise<void> {
  const { queueLock } = session;
  return queueLock.run(async () => {
    await TrackPlayer.skip(index);
    await TrackPlayer.play();
  });
}

async function playQueueIndex(
  session: NativeSession,
  queue: QueueStoreAccess,
  index: number,
): Promise<void> {
  try {
    await skipToIndexAndPlay(session, index);
  } catch (err) {
    if (!isIndexOutOfBounds(err)) throw err;
    warnPlayback('skip target outside the native queue window; rebuilding', { index }, err);
    await loadNativeQueue(session, orderedQueueTracks(queue.getState()), index);
  }
}

function removeQueuedIndex(session: NativeSession, index: number): Promise<void> {
  const { queueLock } = session;
  return queueLock
    .run(() => TrackPlayer.remove(index))
    .catch((err: unknown) => {
      if (!isIndexOutOfBounds(err)) throw err;
    });
}

function createQueueCommands(
  session: NativeSession,
  queue: QueueStoreAccess,
  memory: PlaybackMemory,
): QueueCommands {
  const { queueLock, stores } = session;
  function currentKey(): TrackKey | null {
    return displayedKey(queue, memory);
  }
  return {
    reorderUpcoming: (upcoming) =>
      reportingQueueFailure(stores, currentKey, 'reorderUpcoming', () =>
        reorderUpcomingNative(session, queue, upcoming),
      ),
    appendToQueue: (track) =>
      reportingQueueFailure(stores, currentKey, 'appendToQueue', () =>
        appendNativeTrack(session, queue, track),
      ),
    insertNext: (track, position) =>
      reportingQueueFailure(stores, currentKey, 'insertNext', () =>
        insertNativeTrackNext(session, queue, track, position),
      ),
    skipToQueueIndex: (index) =>
      reportingQueueFailure(stores, currentKey, 'skipToQueueIndex', () =>
        playQueueIndex(session, queue, index),
      ),
    skipNext: () =>
      reportingQueueFailure(stores, currentKey, 'skipNext', () =>
        queueLock.run(() => TrackPlayer.skipToNext()),
      ),
    skipPrevious: () =>
      reportingQueueFailure(stores, currentKey, 'skipPrevious', () =>
        queueLock.run(() => TrackPlayer.skipToPrevious()),
      ),
    removeQueueIndex: (index) =>
      reportingQueueFailure(stores, currentKey, 'removeQueueIndex', () =>
        removeQueuedIndex(session, index),
      ),
  };
}

type TransportCommands = Pick<PlaybackControls, 'pause' | 'resume' | 'seekTo' | 'setRate' | 'stop'>;

function stopNativePlayback(session: NativeSession): Promise<void> {
  const { loadTokens, queueLock } = session;
  loadTokens.invalidate();
  return ignoringNativeRejection(() => queueLock.run(() => clearNativeQueue(session)));
}

function movePlaybackTo(
  session: NativeSession,
  positionMs: number,
  memory: PlaybackMemory,
): Promise<void> {
  const { queueLock } = session;
  return queueLock.run(async () => {
    await TrackPlayer.seekTo(msToSeconds(positionMs));
    if (memory.isPlaying) await TrackPlayer.play();
  });
}

function createTransportCommands(
  session: NativeSession,
  queue: QueueStoreAccess,
  setTrack: SetDisplayedTrack,
  memory: PlaybackMemory,
): TransportCommands {
  const { playStart, queueLock, stores } = session;
  return {
    pause: () => {
      void ignoringNativeRejection(() => queueLock.run(() => TrackPlayer.pause()));
    },
    resume: () => {
      playStart.markPlayRequested('resume');
      void ignoringNativeRejection(() => queueLock.run(() => TrackPlayer.play()));
    },
    seekTo: (ms) => {
      void reportingQueueFailure(
        stores,
        () => displayedKey(queue, memory),
        'seekTo',
        () => movePlaybackTo(session, ms, memory),
      );
    },
    setRate: (rate) => {
      void ignoringNativeRejection(() => TrackPlayer.setRate(rate));
    },
    stop: () => {
      void stopNativePlayback(session);
      setTrack(null);
      clearPlaybackError(stores.error);
    },
  };
}

export function createNativePlaybackActions(
  session: NativeSession,
  queue: QueueStoreAccess,
  setTrack: SetDisplayedTrack,
  initialIsPlaying = false,
): NativePlaybackActions {
  const memory: PlaybackMemory = { lastPlayedTrack: null, isPlaying: initialIsPlaying };

  return {
    controls: {
      ...createLoadCommands(session, queue, setTrack, memory),
      ...createQueueCommands(session, queue, memory),
      ...createTransportCommands(session, queue, setTrack, memory),
    },
    syncIsPlaying: (isPlaying) => {
      memory.isPlaying = isPlaying;
    },
    rememberTrack: (track) => {
      memory.lastPlayedTrack = track;
    },
  };
}
