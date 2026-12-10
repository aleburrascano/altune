import type { PlaybackTrack } from '@shared/catalog';
import type { QueueStore } from '@features/playback/core/queue/store';
import { orderedQueueTracks, type QueueSource } from '@features/playback/core/queue/state';
import type { QueuePlaybackControls, QueueTransport } from '@features/playback/ports/queuePorts';

export function queuePlaybackOn(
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

  function playFromList(
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: QueueSource | null,
  ) {
    const { ordered, currentIndex } = store.getState().loadQueue(tracks, startIndex, source);
    void startQueue(ordered, currentIndex);
  }

  function shuffleFromList(tracks: readonly PlaybackTrack[], source: QueueSource | null) {
    const { ordered, currentIndex } = store.getState().loadShuffled(tracks, source);
    if (ordered.length === 0) return;
    void startQueue(ordered, currentIndex);
  }

  function playTrack(track: PlaybackTrack) {
    store.getState().loadQueue([track], 0, null);
    void startQueue([track], 0);
  }

  function addToQueue(track: PlaybackTrack) {
    const s = store.getState();
    if (orderedQueueTracks(s).length === 0) {
      playTrack(track);
      return;
    }
    s.enqueue(track);
    void appendToQueue(track);
  }

  function addToQueueMany(tracks: readonly PlaybackTrack[]) {
    if (tracks.length === 0) return;
    const s = store.getState();
    if (orderedQueueTracks(s).length === 0) {
      playFromList(tracks, 0, null);
      return;
    }
    void reorderUpcoming(s.enqueueMany(tracks));
  }

  function playNext(track: PlaybackTrack) {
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
  }

  function skipToNext() {
    void skipNext();
  }

  function skipToPrevious() {
    void skipPrevious();
  }

  function skipToIndex(index: number) {
    store.getState().skipToIndex(index);
    void skipToQueueIndex(index);
  }

  function removeFromQueue(index: number) {
    store.getState().removeFromQueue(index);
    void removeQueueIndex(index);
  }

  function moveQueueItem(fromIndex: number, toIndex: number) {
    void reorderUpcoming(store.getState().reorderQueue(fromIndex, toIndex));
  }

  function clearUpcoming() {
    store.getState().clearUpcoming();
    void reorderUpcoming([]);
  }

  function toggleShuffle() {
    void reorderUpcoming(store.getState().toggleShuffle());
  }

  function cycleRepeatMode() {
    store.getState().cycleRepeatMode();
  }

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
