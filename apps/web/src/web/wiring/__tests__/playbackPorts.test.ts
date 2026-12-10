import { describe, expect, it } from 'vitest';
import { fakePlayer } from '@testing/fakePlayer';
import { createLibraryPlayback } from '@/web/wiring/playbackPorts';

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
