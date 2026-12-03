afterEach(() => {
  localStorage.clear();
});

describe('the device file store the app builds its stores over on web', () => {
  it('keeps every file in localStorage', () => {
    const { deviceFileStore } = require('@shared/files');

    const dir = deviceFileStore.openDirectory('preferences');
    dir.create();
    dir.openFile('theme.json').write('"light"');

    expect(localStorage.getItem('altune:file:preferences/theme.json')).toBe('"light"');
  });
});
