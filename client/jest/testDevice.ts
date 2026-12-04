import { createDevice, deviceExpoRuntime } from '@shared/device';

export const testDevice = createDevice({
  runtime: deviceExpoRuntime(),
  build: { platform: 'ios', commit: undefined },
});
