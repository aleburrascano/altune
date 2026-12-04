import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';
import { testDevice } from '@testing/testDevice';

describe('playsThroughTrackPlayer on web', () => {
  it('is false', () => {
    expect(playsThroughTrackPlayer(testDevice)).toBe(false);
  });
});
