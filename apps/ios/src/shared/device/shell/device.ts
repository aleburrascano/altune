import { isExpoGoEnvironment, runningUpdateIdOf } from '@shared/device/core/runtimeFacts';
import { telemetryVersionOf, versionLabel, versionOf } from '@shared/device/core/versionLabel';
import type { AppRuntime, Build } from '@shared/device/ports/appRuntime';

interface DeviceDeps {
  runtime: AppRuntime;
  build: Build;
}

export function createDevice({ runtime, build }: DeviceDeps) {
  function appVersion(): string {
    return versionOf(runtime.manifestVersion());
  }

  function appVersionLabel(): string {
    return versionLabel(appVersion(), runningUpdateIdOf(runtime.updates()));
  }

  return {
    appVersion,
    appVersionLabel,
    platformName: (): string => build.platform,
    telemetryVersion: (): string => telemetryVersionOf(build.commit, appVersionLabel()),
    declaredAppScheme: (): string | readonly string[] | undefined => runtime.declaredScheme(),
    isExpoGoRuntime: (): boolean => isExpoGoEnvironment(runtime.executionEnvironment()),
  };
}

export type Device = ReturnType<typeof createDevice>;
