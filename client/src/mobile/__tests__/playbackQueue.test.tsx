import { act } from '@testing-library/react-native';

import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { testQueue } from '@testing/fakes/playback/testQueue';
import { makeIdlePlayback } from '@testing/factories';
import { playerQueue } from '@/mobile/bridges/playbackQueue';

const FIRST: PlaybackTrack = {
  source: { kind: 'library', trackId: asTrackId('t1') },
  title: 'First',
  artist: 'Artist',
  artworkUrl: null,
};

const SECOND: PlaybackTrack = { ...FIRST, source: { kind: 'library', trackId: asTrackId('t2') } };

beforeEach(() => {
  testQueue.getState().clearQueue();
});

describe('the player bridge to the queue', () => {
  it('hands the player the queue store the app built', () => {
    testQueue.getState().loadQueue([FIRST, SECOND], 1, null);

    expect(playerQueue(testQueue).store.getState().currentTrack()).toEqual(SECOND);
  });

  it('lets the player skip to the next queued track through the player transport', () => {
    const playback = makeIdlePlayback();

    const controls = playerQueue(testQueue).controlsOn(playback);
    act(() => {
      controls.skipToNext();
    });

    expect(playback.skipNext).toHaveBeenCalledTimes(1);
  });
});
