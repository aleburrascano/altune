import { create } from 'zustand';

import type { PlaybackTrack } from '@shared/catalog';
import type { Random } from '@shared/id';
import { clamp } from '@shared/math';
import {
  identityOrder,
  orderedQueueTracks,
  type QueueState,
  type QueueStoreState,
  type QueueView,
} from '@features/playback/core/queue/state';

import {
  currentAfterMove,
  currentAfterRemoval,
  fisherYates,
  freshQueue,
  isPositionIn,
  listOrderAfter,
  movedOrder,
  reorderTail,
  REPEAT_CYCLE,
  resolveSyncTarget,
  trackAt,
  withAppended,
  withoutTrack,
  withoutUpcoming,
  withWholeQueueShuffled,
} from '@features/playback/core/queue/order';

const INITIAL: QueueState = {
  tracks: [],
  playOrder: [],
  upNext: [],
  appended: [],
  currentIndex: -1,
  repeatMode: 'all',
  shuffled: false,
  source: null,
  resumePositionMs: 0,
  generation: 0,
};

interface QueueStoreDeps {
  random: Random;
}

export function createQueueStore({ random }: QueueStoreDeps) {
  return create<QueueStoreState>((set, get) => buildQueueStore(set, get, random));
}

export type QueueStore = ReturnType<typeof createQueueStore>;

type Setter = (
  partial: Partial<QueueStoreState> | ((s: QueueStoreState) => Partial<QueueStoreState>),
) => void;

function buildQueueStore(set: Setter, get: () => QueueStoreState, random: Random): QueueStoreState {
  const shuffle = fisherYates(random);
  return {
    ...INITIAL,

    loadQueue: (tracks, startIndex, source) => {
      const playOrder = identityOrder(tracks.length);
      set(
        freshQueue({
          tracks,
          playOrder,
          currentIndex: playOrder.length === 0 ? -1 : startIndex,
          shuffled: false,
          source,
          generation: get().generation,
        }),
      );
      return queueView(get());
    },

    loadShuffled: (tracks, source) => {
      const playOrder = shuffle(identityOrder(tracks.length));
      set(
        freshQueue({
          tracks,
          playOrder,
          currentIndex: tracks.length === 0 ? -1 : 0,
          shuffled: true,
          source,
          generation: get().generation,
        }),
      );
      return queueView(get());
    },

    restoreQueue: ({ tracks, playOrder, currentIndex, source, shuffled }) => {
      const clampedIdx = playOrder.length === 0 ? -1 : clamp(currentIndex, 0, playOrder.length - 1);
      set(
        freshQueue({
          tracks,
          playOrder,
          currentIndex: clampedIdx,
          shuffled,
          source,
          generation: get().generation,
        }),
      );
    },

    enqueue: (track) => set((s) => withAppended(s, [track])),

    enqueueMany: (tracks) => {
      set((s) => withAppended(s, tracks));
      return upcomingTracks(get());
    },

    playNext: (track) => {
      const { tracks, playOrder, currentIndex, upNext } = get();
      const newTrackIndex = tracks.length;
      const insertAt = currentIndex + 1;
      const newOrder = [
        ...playOrder.slice(0, insertAt),
        newTrackIndex,
        ...playOrder.slice(insertAt),
      ];
      set({
        tracks: [...tracks, track],
        playOrder: newOrder,
        upNext: [...upNext, newTrackIndex],
      });
    },

    skipToNext: () => {
      const { tracks, playOrder, currentIndex, repeatMode } = get();
      if (tracks.length === 0) return null;

      const next = currentIndex + 1;
      if (next < playOrder.length) {
        set({ currentIndex: next });
        return trackAt(tracks, playOrder, next);
      }
      if (repeatMode === 'all') {
        set({ currentIndex: 0 });
        return trackAt(tracks, playOrder, 0);
      }
      return null;
    },

    skipToPrevious: () => {
      const { tracks, playOrder, currentIndex, repeatMode } = get();
      if (tracks.length === 0) return null;

      const prev = currentIndex - 1;
      if (prev >= 0) {
        set({ currentIndex: prev });
        return trackAt(tracks, playOrder, prev);
      }
      if (repeatMode === 'all') {
        const last = playOrder.length - 1;
        set({ currentIndex: last });
        return trackAt(tracks, playOrder, last);
      }
      set({ currentIndex: 0 });
      return trackAt(tracks, playOrder, 0);
    },

    skipToIndex: (index) => {
      const { tracks, playOrder } = get();
      if (!isPositionIn(playOrder.length, index)) return null;
      set({ currentIndex: index });
      return trackAt(tracks, playOrder, index);
    },

    syncCurrentIndex: (index, key) => {
      const { tracks, playOrder, currentIndex } = get();
      const target = resolveSyncTarget(tracks, playOrder, index, key);
      if (target === null || target === currentIndex) return;
      set({ currentIndex: target });
    },

    setResumePosition: (positionMs) => {
      set({ resumePositionMs: Math.max(0, positionMs) });
    },

    toggleShuffle: () => {
      const state = get();
      const { tracks, playOrder, currentIndex, shuffled } = state;
      if (tracks.length <= 1) return upcomingTracks(state);

      if (!shuffled) {
        set(withWholeQueueShuffled(state, random));
        return upcomingTracks(get());
      }
      set({
        playOrder: reorderTail(
          playOrder,
          currentIndex,
          state,
          listOrderAfter(playOrder[currentIndex]),
        ),
        shuffled: false,
      });
      return upcomingTracks(get());
    },

    setShuffled: (shuffled) => {
      set({ shuffled });
    },

    cycleRepeatMode: () => {
      set((s) => ({ repeatMode: REPEAT_CYCLE[s.repeatMode] }));
    },

    setRepeatMode: (mode) => {
      set({ repeatMode: mode });
    },

    reorderQueue: (fromIndex, toIndex) => {
      const { playOrder, currentIndex } = get();
      if (fromIndex === toIndex) return upcomingTracks(get());
      if (!isPositionIn(playOrder.length, fromIndex)) return upcomingTracks(get());
      if (!isPositionIn(playOrder.length, toIndex)) return upcomingTracks(get());
      set({
        playOrder: movedOrder(playOrder, fromIndex, toIndex),
        currentIndex: currentAfterMove(currentIndex, fromIndex, toIndex),
      });
      return upcomingTracks(get());
    },

    removeFromQueue: (index) => {
      const { tracks, playOrder, currentIndex, shuffled, upNext, appended } = get();
      if (index < 0 || index >= playOrder.length) return;
      const trackIdx = playOrder[index];
      if (trackIdx === undefined) return;
      const newTracks = tracks.filter((_, i) => i !== trackIdx);
      if (newTracks.length === 0) {
        set({ ...INITIAL, generation: get().generation + 1 });
        return;
      }
      const newOrder = withoutTrack(playOrder, trackIdx);
      const newCurrent = currentAfterRemoval(currentIndex, index, newOrder.length);
      set({
        tracks: newTracks,
        playOrder: newOrder,
        upNext: withoutTrack(upNext, trackIdx),
        appended: withoutTrack(appended, trackIdx),
        currentIndex: newCurrent,
        shuffled: shuffled && newTracks.length > 1,
      });
    },

    clearUpcoming: () => {
      const state = get();
      const kept = state.playOrder.slice(0, state.currentIndex + 1);
      if (kept.length === state.playOrder.length) return;
      if (kept.length === 0) {
        set({ ...INITIAL, generation: state.generation + 1 });
        return;
      }
      set(withoutUpcoming(state, kept));
    },

    clearQueue: () => set({ ...INITIAL, generation: get().generation + 1 }),

    currentTrack: () => {
      const { tracks, playOrder, currentIndex } = get();
      if (tracks.length === 0 || currentIndex < 0) return null;
      return trackAt(tracks, playOrder, currentIndex);
    },

    hasNext: () => {
      const { playOrder, currentIndex, repeatMode } = get();
      if (playOrder.length === 0) return false;
      if (repeatMode === 'all') return true;
      return currentIndex < playOrder.length - 1;
    },

    hasPrevious: () => {
      const { playOrder, currentIndex, repeatMode } = get();
      if (playOrder.length === 0) return false;
      if (repeatMode === 'all') return true;
      return currentIndex > 0;
    },
  };
}

function queueView(state: QueueState): QueueView {
  return { ordered: orderedQueueTracks(state), currentIndex: state.currentIndex };
}

function upcomingTracks(state: QueueState): PlaybackTrack[] {
  return orderedQueueTracks(state).slice(state.currentIndex + 1);
}
