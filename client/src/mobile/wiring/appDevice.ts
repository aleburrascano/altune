import { createDevice, deviceExpoRuntime, type Build } from '@shared/device';

export function createAppDevice(build: Build) {
  return createDevice({ runtime: deviceExpoRuntime(), build });
}
