function offlineDownloadsSupportedOn(os: string): boolean {
  let loaded = false;
  jest.isolateModules(() => {
    Reflect.set(require('react-native').Platform, 'OS', os);
    loaded = require('@features/offline/core/offlineSupport').offlineDownloadsSupported;
  });
  return loaded;
}

describe('offlineDownloadsSupported', () => {
  it.each(['ios', 'android'])('is true on %s, where downloads are pinned to disk', (os) => {
    expect(offlineDownloadsSupportedOn(os)).toBe(true);
  });
});
