import { describe, expect, it } from 'vitest';
import { fakePlayer } from '@testing/fakePlayer';
import { createLibraryPlayback } from '@/web/wiring/playbackPorts';

function recordingPlayer() {
  const calls: string[] = [];
  const player = {
    ...fakePlayer(),
    playTracks: () => {
      calls.push('play');
    },
    toggleShuffle: () => {
      calls.push('shuffle');
    },
  };
  return { calls, player };
}

const READY = [
  {
    trackId: 't-1',
    title: 'First Light',
    artist: 'Ada Artist',
    artworkUrl: null,
    durationSeconds: 215,
  },
];

describe('the library playback port', () => {
  it('shuffles after starting the tracks', () => {
    const { calls, player } = recordingPlayer();

    const outcome = createLibraryPlayback(player).shuffle({ kind: 'library', tracks: READY });

    expect(outcome.started).toBe(true);
    expect(calls).toEqual(['play', 'shuffle']);
  });

  it('starts nothing and does not shuffle when there is nothing to play', () => {
    const { calls, player } = recordingPlayer();

    const outcome = createLibraryPlayback(player).shuffle({ kind: 'library', tracks: [] });

    expect(outcome).toEqual({ started: false, notice: 'There is nothing to play yet.' });
    expect(calls).toEqual([]);
  });
});
