import type { Lyrics, LyricsPort, Player, PlayerSnapshot } from '@features/playback';

export const NO_LYRICS: Lyrics = {
  plain: '',
  syncedLines: [],
  writers: [],
  copyright: '',
  degraded: false,
};

export function fakeLyricsPort(result: Lyrics | Error = NO_LYRICS): LyricsPort {
  return {
    get: () => (result instanceof Error ? Promise.reject(result) : Promise.resolve(result)),
  };
}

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
  rate: 1,
  volume: 1,
  sleepMinutesLeft: null,
  playingFrom: null,
  currentUnavailable: false,
};

function nothing(): void {}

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
    setRate: nothing,
    setVolume: nothing,
    startSleep: nothing,
    cancelSleep: nothing,
    warm: nothing,
    start: nothing,
    flush: nothing,
    reset: nothing,
  };
}
