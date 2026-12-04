import { createExpoAppRuntime } from '@shared/device/adapters/expoAppRuntime';
import { isPrerender } from '@shared/device/core/isPrerender';
import { isWebPlatform } from '@shared/device/core/isWebPlatform';
import { webOrigin } from '@shared/device/core/webOrigin';

export { createExpoAppRuntime, isPrerender, isWebPlatform, webOrigin };
export type { ExpoSources } from '@shared/device/adapters/expoAppRuntime';
export type { AppRuntime, Build, UpdatesState } from '@shared/device/ports/appRuntime';
export {
  appVersion,
  appVersionLabel,
  declaredAppScheme,
  installAppRuntime,
  installBuild,
  isExpoGoRuntime,
  platformName,
  telemetryVersion,
} from '@shared/device/shell/device';
