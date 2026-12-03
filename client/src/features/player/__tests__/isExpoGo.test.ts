import type * as Device from '@shared/device';
import type * as Player from '@features/player/core/isExpoGo';

function runtimeIn(executionEnvironment: string): Device.AppRuntime {
  return {
    manifestVersion: () => undefined,
    declaredScheme: () => undefined,
    executionEnvironment: () => executionEnvironment,
    updates: () => ({ isEnabled: false, isEmbeddedLaunch: true, updateId: null }),
  };
}

function loadIsExpoGo(executionEnvironment: string): boolean {
  let isExpoGo = false;
  jest.isolateModules(() => {
    const device: typeof Device = require('@shared/device');
    device.installAppRuntime(runtimeIn(executionEnvironment));
    const player: typeof Player = require('@features/player/core/isExpoGo');
    isExpoGo = player.isExpoGo;
  });
  return isExpoGo;
}

describe('isExpoGo', () => {
  it('is true when the execution environment is the Expo Go store client', () => {
    expect(loadIsExpoGo('storeClient')).toBe(true);
  });

  it('is false when the execution environment is a standalone build', () => {
    expect(loadIsExpoGo('standalone')).toBe(false);
  });
});
