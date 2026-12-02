import { useCallback } from 'react';

import type { PlaybackTrack } from '@shared/catalog';
import type { QueueStore } from '@features/queue/core/queueStore';
import { orderedQueueTracks, type QueueSource } from '@features/queue/core/queueState';
import type { QueuePlaybackControls, QueueTransport } from '@features/queue/ports/ports';

export function useQueuePlaybackOn(
  transport: QueueTransport,
  store: QueueStore,
): QueuePlaybackControls {
  const {
    startQueue,
    skipNext,
    skipPrevious,
    skipToQueueIndex,
    removeQueueIndex,
    reorderUpcoming,
    appendToQueue,
    insertNext,
  } = transport;

  const playFromList = useCallback(
    (tracks: readonly PlaybackTrack[], startIndex: number, source: QueueSource | null) => {
      const { ordered, currentIndex } = store.getState().loadQueue(tracks, startIndex, source);
      void startQueue(ordered, currentIndex);
    },
    [store, startQueue],
  );

  const shuffleFromList = useCallback(
    (tracks: readonly PlaybackTrack[], source: QueueSource | null) => {
      const { ordered, currentIndex } = store.getState().loadShuffled(tracks, source);
      if (ordered.length === 0) return;
      void startQueue(ordered, currentIndex);
    },
    [store, startQueue],
  );

  const playTrack = useCallback(
    (track: PlaybackTrack) => {
      store.getState().loadQueue([track], 0, null);
      void startQueue([track], 0);
    },
    [store, startQueue],
  );

  const addToQueue = useCallback(
    (track: PlaybackTrack) => {
      const s = store.getState();
      if (orderedQueueTracks(s).length === 0) {
        playTrack(track);
        return;
      }
      s.enqueue(track);
      void appendToQueue(track);
    },
    [store, playTrack, appendToQueue],
  );

  const addToQueueMany = useCallback(
    (tracks: readonly PlaybackTrack[]) => {
      if (tracks.length === 0) return;
      const s = store.getState();
      if (orderedQueueTracks(s).length === 0) {
        playFromList(tracks, 0, null);
        return;
      }
      void reorderUpcoming(s.enqueueMany(tracks));
    },
    [store, playFromList, reorderUpcoming],
  );

  const playNext = useCallback(
    (track: PlaybackTrack) => {
      const s = store.getState();
      const queueLength = orderedQueueTracks(s).length;
      if (queueLength === 0) {
        playTrack(track);
        return;
      }
      const insertPos = s.currentIndex + 1;
      s.playNext(track);
      if (insertPos >= queueLength) {
        void appendToQueue(track);
      } else {
        void insertNext(track, insertPos);
      }
    },
    [store, playTrack, appendToQueue, insertNext],
  );

  const skipToNext = useCallback(() => {
    void skipNext();
  }, [skipNext]);

  const skipToPrevious = useCallback(() => {
    void skipPrevious();
  }, [skipPrevious]);

  const skipToIndex = useCallback(
    (index: number) => {
      store.getState().skipToIndex(index);
      void skipToQueueIndex(index);
    },
    [store, skipToQueueIndex],
  );

  const removeFromQueue = useCallback(
    (index: number) => {
      store.getState().removeFromQueue(index);
      void removeQueueIndex(index);
    },
    [store, removeQueueIndex],
  );

  const moveQueueItem = useCallback(
    (fromIndex: number, toIndex: number) => {
      void reorderUpcoming(store.getState().reorderQueue(fromIndex, toIndex));
    },
    [store, reorderUpcoming],
  );

  const clearUpcoming = useCallback(() => {
    store.getState().clearUpcoming();
    void reorderUpcoming([]);
  }, [store, reorderUpcoming]);

  const toggleShuffle = useCallback(() => {
    void reorderUpcoming(store.getState().toggleShuffle());
  }, [store, reorderUpcoming]);

  const cycleRepeatMode = useCallback(() => {
    store.getState().cycleRepeatMode();
  }, [store]);

  return {
    playFromList,
    shuffleFromList,
    playTrack,
    addToQueue,
    addToQueueMany,
    playNext,
    skipToNext,
    skipToPrevious,
    skipToIndex,
    removeFromQueue,
    moveQueueItem,
    clearUpcoming,
    toggleShuffle,
    cycleRepeatMode,
  };
}
