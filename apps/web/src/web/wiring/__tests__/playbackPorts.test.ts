import type { Player, PlayerSnapshot } from '@features/playback';
import { fakePlayer, IDLE_SNAPSHOT } from '@testing/fakePlayer';
import { describe, expect, it } from 'vitest';
import { createLibraryPlayback } from '@/web/wiring/playbackPorts';

function createNowPlaying(player: Player) {
  return createLibraryPlayback(player).nowPlaying;
}

function recordingPlayer() {
  const calls: string[] = [];
  const player = {
    ...fakePlayer(),
    playTracks: (_tracks: readonly unknown[], startIndex: number) => {
      calls.push(`play@${String(startIndex)}`);
    },
    toggleShuffle: () => {
      calls.push('shuffle');
    },
  };
  return { calls, player };
}

function trackNamed(id: string) {
  return { trackId: id, title: id, artist: 'Ada Artist', artworkUrl: null, durationSeconds: 215 };
}

const FOUR = ['a', 'b', 'c', 'd'].map(trackNamed);
const LOW = 0.1;
const HIGH = 0.99;

describe('the library playback port', () => {
  it('plays from the top', () => {
    const { calls, player } = recordingPlayer();

    createLibraryPlayback(player, () => HIGH).play({ kind: 'library', tracks: FOUR });

    expect(calls).toEqual(['play@0']);
  });

  it('shuffles from a random track, not always the first, then shuffles the rest', () => {
    const low = recordingPlayer();
    const high = recordingPlayer();

    const outcome = createLibraryPlayback(low.player, () => LOW).shuffle({
      kind: 'library',
      tracks: FOUR,
    });
    createLibraryPlayback(high.player, () => HIGH).shuffle({ kind: 'library', tracks: FOUR });

    expect(outcome.started).toBe(true);
    expect(low.calls).toEqual(['play@0', 'shuffle']);
    expect(high.calls).toEqual(['play@3', 'shuffle']);
  });

  it('starts nothing and does not shuffle when there is nothing to play', () => {
    const { calls, player } = recordingPlayer();

    const outcome = createLibraryPlayback(player).shuffle({ kind: 'library', tracks: [] });

    expect(outcome).toEqual({ started: false, notice: 'There is nothing to play yet.' });
    expect(calls).toEqual([]);
  });
});

function playerShowing(snapshot: PlayerSnapshot) {
  let shown = snapshot;
  const listeners = new Set<() => void>();
  return {
    player: {
      ...fakePlayer(),
      getSnapshot: () => shown,
      subscribe: (listener: () => void) => {
        listeners.add(listener);
        return () => {
          listeners.delete(listener);
        };
      },
    },
    show: (next: PlayerSnapshot) => {
      shown = next;
      for (const listener of listeners) listener();
    },
  };
}

describe('the library now playing store', () => {
  const song = {
    ...trackNamed('a'),
    key: 'a',
    previewUrl: null,
    searchId: null,
    resultSignature: null,
  };

  it('says nothing is playing while the player is idle', () => {
    const { player } = playerShowing(IDLE_SNAPSHOT);

    expect(createNowPlaying(player).getSnapshot()).toEqual({ trackId: null, paused: true });
  });

  it('names the current library track and whether it is paused', () => {
    const { player, show } = playerShowing(IDLE_SNAPSHOT);
    const store = createNowPlaying(player);

    show({ ...IDLE_SNAPSHOT, current: song, phase: 'playing' });
    expect(store.getSnapshot()).toEqual({ trackId: 'a', paused: false });

    show({ ...IDLE_SNAPSHOT, current: song, phase: 'paused' });
    expect(store.getSnapshot()).toEqual({ trackId: 'a', paused: true });
  });

  it('hands back the same snapshot while only the position moves, so nothing re-renders', () => {
    const { player, show } = playerShowing({ ...IDLE_SNAPSHOT, current: song, phase: 'playing' });
    const store = createNowPlaying(player);
    const before = store.getSnapshot();

    show({ ...IDLE_SNAPSHOT, current: song, phase: 'playing', positionMs: 5000 });

    expect(store.getSnapshot()).toBe(before);
  });

  it('is filled into the library playback port and follows the same player', () => {
    const { player, show } = playerShowing(IDLE_SNAPSHOT);
    const port = createLibraryPlayback(player);
    let heard = 0;
    port.nowPlaying.subscribe(() => {
      heard += 1;
    });

    show({ ...IDLE_SNAPSHOT, current: song, phase: 'playing' });

    expect(heard).toBe(1);
    expect(port.nowPlaying.getSnapshot().trackId).toBe('a');
  });

  it('has no track id for a preview', () => {
    const preview = { ...song, trackId: null };
    const { player } = playerShowing({ ...IDLE_SNAPSHOT, current: preview, phase: 'playing' });

    expect(createNowPlaying(player).getSnapshot().trackId).toBeNull();
  });
});
