import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';

describe('playsThroughTrackPlayer on web', () => {
  it('is false', () => {
    expect(playsThroughTrackPlayer).toBe(false);
  });
});
