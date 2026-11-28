import { isExpoGo } from '@features/player/core/isExpoGo';
import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';

describe('playsThroughTrackPlayer', () => {
  it('holds natively exactly when the app is not running in Expo Go', () => {
    expect(playsThroughTrackPlayer).toBe(!isExpoGo);
  });
});
