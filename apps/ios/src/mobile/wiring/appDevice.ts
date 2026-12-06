import { createDevice, deviceExpoRuntime, type Build } from '@shared/device';
import { publicEnv } from '@/mobile/wiring/publicEnv';

export function createEnvDevice(platform: Build['platform']) {
  return createDevice({
    runtime: deviceExpoRuntime(),
    build: { platform, commit: publicEnv(process.env.EXPO_PUBLIC_BUILD_COMMIT) },
  });
}
