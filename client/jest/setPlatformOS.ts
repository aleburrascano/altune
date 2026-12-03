import { Platform } from 'react-native';

import * as isWebPlatformModule from '@shared/device/core/isWebPlatform';

const nativeIsWebPlatform = isWebPlatformModule.isWebPlatform;

afterEach(() => {
  Reflect.set(isWebPlatformModule, 'isWebPlatform', nativeIsWebPlatform);
});

export function setPlatformOS(os: string): void {
  Reflect.set(Platform, 'OS', os);
  Reflect.set(isWebPlatformModule, 'isWebPlatform', () => os === 'web');
}
