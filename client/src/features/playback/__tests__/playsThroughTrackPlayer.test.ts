import { createDevice, type AppRuntime } from '@shared/device';
import { playsThroughTrackPlayer } from '@features/playback/core/playsThroughTrackPlayer';

function deviceIn(executionEnvironment: string) {
  const runtime: AppRuntime = {
    manifestVersion: () => undefined,
    declaredScheme: () => undefined,
    executionEnvironment: () => executionEnvironment,
    updates: () => ({ isEnabled: false, isEmbeddedLaunch: true, updateId: null }),
  };
  return createDevice({ runtime, build: { platform: 'ios', commit: undefined } });
}

describe('playsThroughTrackPlayer', () => {
  it('holds natively in a standalone build', () => {
    expect(playsThroughTrackPlayer(deviceIn('standalone'))).toBe(true);
  });

  it('does not hold in the Expo Go store client', () => {
    expect(playsThroughTrackPlayer(deviceIn('storeClient'))).toBe(false);
  });
});
