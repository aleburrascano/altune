import { createExpoAppRuntime, deviceExpoRuntime } from '@shared/device/adapters/expoAppRuntime';
import { isPrerender } from '@shared/device/core/isPrerender';
import { isWebPlatform } from '@shared/device/core/isWebPlatform';
import { webOrigin } from '@shared/device/core/webOrigin';

export { createExpoAppRuntime, deviceExpoRuntime, isPrerender, isWebPlatform, webOrigin };
export type { ExpoSources } from '@shared/device/adapters/expoAppRuntime';
export type { AppRuntime, Build, UpdatesState } from '@shared/device/ports/appRuntime';
export { createDevice } from '@shared/device/shell/device';
export type { Device } from '@shared/device/shell/device';
export { DeviceProvider, useDevice } from '@shared/device/view/DeviceProvider';
