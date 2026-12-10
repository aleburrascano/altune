import '@types/jest';

declare global {
  namespace NodeJS {
    interface Require {
      (id: '@testing/doubles/fetch.js'): typeof import('@testing/doubles/fetch.js');
      (id: 'react-native'): typeof import('react-native');
      (id: '@shared/apiConfig'): typeof import('@shared/apiConfig');
      (id: '@shared/auth'): typeof import('@shared/auth');
      (id: '@shared/catalog'): typeof import('@shared/catalog');
      (id: '@shared/device'): typeof import('@shared/device');
      (id: '@shared/files'): typeof import('@shared/files');
      (id: '@/mobile'): typeof import('@/mobile');
      (
        id: '@features/offline/core/offlineSupport',
      ): typeof import('@features/offline/core/offlineSupport');
      (id: '@features/playback/core/isExpoGo'): typeof import('@features/playback/core/isExpoGo');
      (id: '@features/offline/__tests__/fakes'): typeof import('@features/offline/__tests__/fakes');
      (
        id: 'abort-controller/dist/abort-controller',
      ): typeof import('abort-controller/dist/abort-controller');
    }
  }

  namespace jest {
    function requireActual(id: '@shared/auth'): typeof import('@shared/auth');
    function requireActual(id: '@shared/session'): typeof import('@shared/session');
    function requireActual(id: '@shared/log'): typeof import('@shared/log');
    function requireActual(id: '@shared/files'): typeof import('@shared/files');
    function requireActual(
      id: '@testing/fakes/playback/testQueue',
    ): typeof import('@testing/fakes/playback/testQueue');
    function requireActual(
      id: '@features/playback/core/playerStores',
    ): typeof import('@features/playback/core/playerStores');
    function requireActual(
      id: '@features/playback/adapters/native/widgetCommands',
    ): typeof import('@features/playback/adapters/native/widgetCommands');
    function requireActual(
      id: '@features/playback/adapters/native/nativeSession',
    ): typeof import('@features/playback/adapters/native/nativeSession');
    function requireActual(
      id: '@testing/doubles/fetch.js',
    ): typeof import('@testing/doubles/fetch.js');

    interface Expect {
      anything(): unknown;
      any(classType: unknown): unknown;
      objectContaining(object: object): unknown;
      arrayContaining(items: readonly unknown[]): unknown;
      stringContaining(text: string): unknown;
      stringMatching(pattern: string | RegExp): unknown;
    }

    interface InverseAsymmetricMatchers {
      objectContaining(object: object): unknown;
      arrayContaining(items: readonly unknown[]): unknown;
      stringContaining(text: string): unknown;
      stringMatching(pattern: string | RegExp): unknown;
    }
  }
}
