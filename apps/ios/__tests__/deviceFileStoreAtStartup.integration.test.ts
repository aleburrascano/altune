const THEME_URI = 'file:///document/preferences/theme.json';

interface FsDouble {
  seedFile(uri: string, contents: string): void;
  readFile(uri: string): string | undefined;
}

function freshApp<T>(start: (fs: FsDouble) => T): T {
  let result!: T;
  jest.isolateModules(() => {
    result = start(require('expo-file-system').__fs);
  });
  return result;
}

function ignoreWarning(): void {}

const storedThroughTheDeviceStore = freshApp((fs) => {
  const { deviceFileStore } = require('@shared/files');
  const dir = deviceFileStore.openDirectory('preferences');
  dir.create();
  dir.openFile('theme.json').write('"light"');
  return fs.readFile(THEME_URI);
});

const schemeAtLaunch = freshApp((fs) => {
  fs.seedFile(THEME_URI, JSON.stringify('light'));
  const { deviceFileStore } = require('@shared/files');
  const { createThemePreference } = require('@shared/ui');
  return createThemePreference({
    files: deviceFileStore,
    log: { warn: ignoreWarning },
  }).getState().scheme;
});

describe('the device file store the app builds its stores over', () => {
  it('is the device filesystem natively', () => {
    expect(storedThroughTheDeviceStore).toBe('"light"');
  });

  it('holds what a store built over it reads back at launch', () => {
    expect(schemeAtLaunch).toBe('light');
  });
});
