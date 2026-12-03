import type { PlaybackTrack } from '@shared/catalog';
import type { QueueStore } from '@features/queue/core/queueStore';
import { orderedQueueTracks, type QueueSource } from '@features/queue/core/queueState';
import type { QueuePlaybackControls, QueueTransport } from '@features/queue/ports/ports';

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

  const live = store.getState;

  function playFromList(
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: QueueSource | null,
  ) {
    const { ordered, currentIndex } = live().loadQueue(tracks, startIndex, source);
    void startQueue(ordered, currentIndex);
  }

  function shuffleFromList(tracks: readonly PlaybackTrack[], source: QueueSource | null) {
    const { ordered, currentIndex } = live().loadShuffled(tracks, source);
    if (ordered.length === 0) return;
    void startQueue(ordered, currentIndex);
  }

  function playTrack(track: PlaybackTrack) {
    live().loadQueue([track], 0, null);
    void startQueue([track], 0);
  }

  function addToQueue(track: PlaybackTrack) {
    const s = live();
    if (orderedQueueTracks(s).length === 0) {
      playTrack(track);
      return;
    }
    s.enqueue(track);
    void appendToQueue(track);
  }

  function addToQueueMany(tracks: readonly PlaybackTrack[]) {
    if (tracks.length === 0) return;
    const s = live();
    if (orderedQueueTracks(s).length === 0) {
      playFromList(tracks, 0, null);
      return;
    }
    void reorderUpcoming(s.enqueueMany(tracks));
  }

  function playNext(track: PlaybackTrack) {
    const s = live();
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
    live().skipToIndex(index);
    void skipToQueueIndex(index);
  }

  function removeFromQueue(index: number) {
    live().removeFromQueue(index);
    void removeQueueIndex(index);
  }

  function moveQueueItem(fromIndex: number, toIndex: number) {
    void reorderUpcoming(live().reorderQueue(fromIndex, toIndex));
  }

  function clearUpcoming() {
    live().clearUpcoming();
    void reorderUpcoming([]);
  }

  function toggleShuffle() {
    void reorderUpcoming(live().toggleShuffle());
  }

  function cycleRepeatMode() {
    live().cycleRepeatMode();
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
