import { describe, expect, it } from 'vitest';
import { bindMediaSession } from '@features/playback/adapters/browser/mediaSession';
import type { MediaSessionLike } from '@features/playback/adapters/browser/mediaSession';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { trackOf } from '@features/playback/__tests__/playerHarness';
import { IDLE_SNAPSHOT, fakePlayer } from '@testing/fakePlayer';

const DURATION_MS = 200_000;
const FAST = 1.5;
const SECOND_MS = 1000;
const SEEK_SECONDS = 30;
const SEEK_OFFSET_SECONDS = 15;
const START_MS = 60_000;
const BLANK = '';
const NO_ARTWORK: readonly MediaImage[] = [];
const QUARTER_SECOND_MS = 250;
const HALF_SECOND_MS = 500;
const DEFAULT_SEEK_MS = 10_000;

const PLAYING: PlayerSnapshot = {
  ...IDLE_SNAPSHOT,
  current: trackOf('a', { artworkUrl: 'https://img.example/a.jpg' }),
  phase: 'playing',
  positionMs: START_MS,
  durationMs: DURATION_MS,
};

interface Rig {
  readonly session: MediaSessionLike;
  readonly handlers: Map<string, MediaSessionActionHandler | null>;
  readonly positions: (MediaPositionState | undefined)[];
  readonly calls: string[];
  publish(next: PlayerSnapshot): void;
}

function rigged(first: PlayerSnapshot): Rig {
  let snapshot = first;
  const listeners = new Set<() => void>();
  const handlers = new Map<string, MediaSessionActionHandler | null>();
  const positions: (MediaPositionState | undefined)[] = [];
  const calls: string[] = [];
  const base = fakePlayer(first);
  const player: Player = {
    ...base,
    getSnapshot: () => snapshot,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    resume: () => {
      calls.push('resume');
    },
    pause: () => {
      calls.push('pause');
    },
    skipNext: () => {
      calls.push('next');
    },
    skipPrevious: () => {
      calls.push('previous');
    },
    seek: (ms) => {
      calls.push(`seek ${String(ms)}`);
    },
  };
  const session: MediaSessionLike = {
    metadata: null,
    playbackState: 'none',
    setActionHandler: (action, handler) => {
      handlers.set(action, handler);
    },
    setPositionState: (state) => {
      positions.push(state);
    },
  };
  bindMediaSession(
    session,
    {
      create: (init) => ({
        album: init.album ?? BLANK,
        artist: init.artist ?? BLANK,
        artwork: init.artwork ?? NO_ARTWORK,
        title: init.title ?? BLANK,
      }),
    },
    player,
  );
  return {
    session,
    handlers,
    positions,
    calls,
    publish: (next) => {
      snapshot = next;
      for (const listener of [...listeners]) listener();
    },
  };
}

function press(rig: Rig, action: string, details: Partial<MediaSessionActionDetails> = {}): void {
  rig.handlers.get(action)?.({ action: 'play', ...details });
}

describe('the media session', () => {
  it('shows the title, artist and artwork, and the playing state', () => {
    const rig = rigged(PLAYING);

    expect(rig.session.metadata).toMatchObject({
      title: 'Title a',
      artist: 'Ada Artist',
      artwork: [{ src: 'https://img.example/a.jpg' }],
    });
    expect(rig.session.playbackState).toBe('playing');
  });

  it('reports the position, duration and speed', () => {
    const rig = rigged({ ...PLAYING, rate: FAST });

    expect(rig.positions).toEqual([
      { duration: DURATION_MS / SECOND_MS, position: START_MS / SECOND_MS, playbackRate: FAST },
    ]);
  });

  it('reports a new speed at once, and skips repeats within the same second', () => {
    const rig = rigged(PLAYING);

    rig.publish({ ...PLAYING, positionMs: START_MS + QUARTER_SECOND_MS });
    rig.publish({ ...PLAYING, positionMs: START_MS + HALF_SECOND_MS, rate: FAST });

    expect(rig.positions.map((state) => state?.playbackRate)).toEqual([1, FAST]);
  });

  it('clears the position when nothing is playing', () => {
    const rig = rigged(PLAYING);

    rig.publish(IDLE_SNAPSHOT);

    expect(rig.positions.at(-1)).toBeUndefined();
    expect(rig.session.metadata).toBeNull();
    expect(rig.session.playbackState).toBe('none');
  });

  it('answers play, pause, previous and next from the lock screen or headset', () => {
    const rig = rigged(PLAYING);

    for (const action of ['play', 'pause', 'previoustrack', 'nexttrack']) press(rig, action);

    expect(rig.calls).toEqual(['resume', 'pause', 'previous', 'next']);
  });

  it('seeks to a time, and back and forward by the offset it is given', () => {
    const rig = rigged(PLAYING);

    press(rig, 'seekto', { seekTime: SEEK_SECONDS });
    press(rig, 'seekbackward', { seekOffset: SEEK_OFFSET_SECONDS });
    press(rig, 'seekforward');

    expect(rig.calls).toEqual([
      `seek ${String(SEEK_SECONDS * SECOND_MS)}`,
      `seek ${String(START_MS - SEEK_OFFSET_SECONDS * SECOND_MS)}`,
      `seek ${String(START_MS + DEFAULT_SEEK_MS)}`,
    ]);
  });

  it('ignores a seek with no usable time', () => {
    const rig = rigged(PLAYING);

    press(rig, 'seekto', {});
    press(rig, 'seekto', { seekTime: Number.NaN });

    expect(rig.calls).toEqual([]);
  });
});
