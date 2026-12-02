import TrackPlayer from 'react-native-track-player';

import type {
  PlaybackControls,
  NativePlaybackActions,
  SetDisplayedTrack,
} from '@features/player/ports/ports';
import { type TrackKey, trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/player/core/queueTypes';

import {
  appendNativeTrack,
  clearNativeQueue,
  insertNativeTrackNext,
  loadNativeQueue,
  loadNativeTrack,
} from '@features/player/adapters/native/loadNativeTrack';
import { reorderUpcomingNative } from '@features/player/adapters/native/rebuildNativeTail';
import { claimSessionReset } from '@features/player/core/loadToken';
import { withNativeQueue } from '@features/player/adapters/native/nativeQueueLock';
import { msToSeconds } from '@features/player/core/time';
import { clearPlaybackError, reportLoadFailure } from '@features/player/core/playbackErrorStore';
import {
  isIndexOutOfBounds,
  reportingQueueFailure,
} from '@features/player/adapters/native/queueFailureReport';
import { redactedPlaybackFailure, warnPlayback } from '@features/player/core/errors';
import { markPlayRequested } from '@features/player/adapters/native/playStartTiming';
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

async function startQueue(...args: Parameters<PlaybackControls['startQueue']>): Promise<void> {
  const [orderedTracks, startIndex] = args;
  markPlayRequested('queue');
  clearPlaybackError();
  try {
    await loadNativeQueue(...args);
  } catch (err) {
    const failed = orderedTracks[startIndex];
    if (failed) reportLoadFailure(failed, err);
  }
}

function createLoadCommands(
  queue: QueueStoreAccess,
  setTrack: SetDisplayedTrack,
  memory: PlaybackMemory,
): LoadCommands {
  const play: PlaybackControls['play'] = async (newTrack) => {
    markPlayRequested('play');
    clearPlaybackError();
    setTrack(newTrack);
    memory.lastPlayedTrack = newTrack;
    queue.getState().clearQueue();

    try {
      await loadNativeTrack(newTrack);
    } catch (err) {
      reportLoadFailure(newTrack, err);
    }
  };

  const retry: PlaybackControls['retry'] = () => {
    clearPlaybackError();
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

function skipToIndexAndPlay(index: number): Promise<void> {
  return withNativeQueue(async () => {
    await TrackPlayer.skip(index);
    await TrackPlayer.play();
  });
}

async function playQueueIndex(queue: QueueStoreAccess, index: number): Promise<void> {
  try {
    await skipToIndexAndPlay(index);
  } catch (err) {
    if (!isIndexOutOfBounds(err)) throw err;
    warnPlayback('skip target outside the native queue window; rebuilding', { index }, err);
    await loadNativeQueue(orderedQueueTracks(queue.getState()), index);
  }
}

function removeQueuedIndex(index: number): Promise<void> {
  return withNativeQueue(() => TrackPlayer.remove(index)).catch((err: unknown) => {
    if (!isIndexOutOfBounds(err)) throw err;
  });
}

function createQueueCommands(queue: QueueStoreAccess, memory: PlaybackMemory): QueueCommands {
  function currentKey(): TrackKey | null {
    return displayedKey(queue, memory);
  }
  return {
    reorderUpcoming: (upcoming) =>
      reportingQueueFailure(currentKey, 'reorderUpcoming', () =>
        reorderUpcomingNative(queue, upcoming),
      ),
    appendToQueue: (track) =>
      reportingQueueFailure(currentKey, 'appendToQueue', () => appendNativeTrack(queue, track)),
    insertNext: (track, position) =>
      reportingQueueFailure(currentKey, 'insertNext', () =>
        insertNativeTrackNext(queue, track, position),
      ),
    skipToQueueIndex: (index) =>
      reportingQueueFailure(currentKey, 'skipToQueueIndex', () => playQueueIndex(queue, index)),
    skipNext: () =>
      reportingQueueFailure(currentKey, 'skipNext', () =>
        withNativeQueue(() => TrackPlayer.skipToNext()),
      ),
    skipPrevious: () =>
      reportingQueueFailure(currentKey, 'skipPrevious', () =>
        withNativeQueue(() => TrackPlayer.skipToPrevious()),
      ),
    removeQueueIndex: (index) =>
      reportingQueueFailure(currentKey, 'removeQueueIndex', () => removeQueuedIndex(index)),
  };
}

type TransportCommands = Pick<PlaybackControls, 'pause' | 'resume' | 'seekTo' | 'setRate' | 'stop'>;

function stopNativePlayback(): Promise<void> {
  claimSessionReset();
  return ignoringNativeRejection(() => withNativeQueue(clearNativeQueue));
}

function movePlaybackTo(positionMs: number, memory: PlaybackMemory): Promise<void> {
  return withNativeQueue(async () => {
    await TrackPlayer.seekTo(msToSeconds(positionMs));
    if (memory.isPlaying) await TrackPlayer.play();
  });
}

function createTransportCommands(
  queue: QueueStoreAccess,
  setTrack: SetDisplayedTrack,
  memory: PlaybackMemory,
): TransportCommands {
  return {
    pause: () => {
      void ignoringNativeRejection(() => withNativeQueue(() => TrackPlayer.pause()));
    },
    resume: () => {
      markPlayRequested('resume');
      void ignoringNativeRejection(() => withNativeQueue(() => TrackPlayer.play()));
    },
    seekTo: (ms) => {
      void reportingQueueFailure(
        () => displayedKey(queue, memory),
        'seekTo',
        () => movePlaybackTo(ms, memory),
      );
    },
    setRate: (rate) => {
      void ignoringNativeRejection(() => TrackPlayer.setRate(rate));
    },
    stop: () => {
      void stopNativePlayback();
      setTrack(null);
      clearPlaybackError();
    },
  };
}

export function createNativePlaybackActions(
  queue: QueueStoreAccess,
  setTrack: SetDisplayedTrack,
  initialIsPlaying = false,
): NativePlaybackActions {
  const memory: PlaybackMemory = { lastPlayedTrack: null, isPlaying: initialIsPlaying };

  return {
    controls: {
      ...createLoadCommands(queue, setTrack, memory),
      ...createQueueCommands(queue, memory),
      ...createTransportCommands(queue, setTrack, memory),
    },
    syncIsPlaying: (isPlaying) => {
      memory.isPlaying = isPlaying;
    },
    rememberTrack: (track) => {
      memory.lastPlayedTrack = track;
    },
  };
}
