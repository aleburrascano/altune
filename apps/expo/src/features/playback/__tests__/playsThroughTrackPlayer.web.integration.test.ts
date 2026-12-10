import { playsThroughTrackPlayer } from '@features/playback/core/playsThroughTrackPlayer';
import { testDevice } from '@testing/test/device';

describe('playsThroughTrackPlayer on web', () => {
  it('is false', () => {
    expect(playsThroughTrackPlayer(testDevice)).toBe(false);
  });
});
