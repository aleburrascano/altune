import type { Player, PlayerSnapshot } from '@features/playback';

export const IDLE_SNAPSHOT: PlayerSnapshot = {
  current: null,
  phase: 'idle',
  positionMs: 0,
  durationMs: 0,
  queue: [],
  currentIndex: 0,
  repeat: 'off',
  shuffled: false,
  failure: null,
};

function nothing(): void {
  return undefined;
}

export function fakePlayer(snapshot: PlayerSnapshot = IDLE_SNAPSHOT): Player {
  return {
    getSnapshot: () => snapshot,
    subscribe: () => nothing,
    playTracks: nothing,
    playNext: nothing,
    enqueue: nothing,
    toggle: nothing,
    pause: nothing,
    resume: nothing,
    seek: nothing,
    skipNext: nothing,
    skipPrevious: nothing,
    jumpTo: nothing,
    moveEntry: nothing,
    removeEntry: nothing,
    toggleShuffle: nothing,
    cycleRepeat: nothing,
    retry: nothing,
    warm: nothing,
    start: nothing,
    flush: nothing,
    reset: nothing,
  };
}
