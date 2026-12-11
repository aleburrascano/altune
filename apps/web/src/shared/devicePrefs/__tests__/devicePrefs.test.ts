import { createLocalPrefsStorage } from '@shared/devicePrefs/adapters/storage/localPrefsStorage';
import type { ThemePreference } from '@shared/devicePrefs/core/prefs';
import { DEVICE_PREF_KEYS, shortcutsOf, themeOf } from '@shared/devicePrefs/core/prefs';
import { createDevicePrefs } from '@shared/devicePrefs/shell/devicePrefs';
import type { MapStorageFaults } from '@testing/mapStorage';
import { MapStorage } from '@testing/mapStorage';
import { describe, expect, it } from 'vitest';

const HEARD_BEFORE_UNSUBSCRIBE = 2;

function build(held: Record<string, string> = {}, faults: MapStorageFaults = {}) {
  const browser = new MapStorage(faults);
  Object.entries(held).forEach(([key, value]) => {
    browser.setItem(key, value);
  });
  const shown: ThemePreference[] = [];
  const store = createDevicePrefs({
    storage: createLocalPrefsStorage(() => browser),
    theme: {
      show: (theme) => {
        shown.push(theme);
      },
    },
  });
  return { browser, shown, store };
}

describe('reading a stored setting', () => {
  it('falls back to the default for a value the app does not know', () => {
    expect(themeOf('sepia')).toBe('system');
    expect(themeOf(null)).toBe('system');
    expect(shortcutsOf('maybe')).toBe('on');
    expect(shortcutsOf(null)).toBe('on');
  });

  it('reads a known value', () => {
    expect(themeOf('dark')).toBe('dark');
    expect(shortcutsOf('off')).toBe('off');
  });
});

describe('the device preferences store', () => {
  it('starts from what the browser kept and shows the theme at once', () => {
    const { store, shown } = build({
      [DEVICE_PREF_KEYS.theme]: 'light',
      [DEVICE_PREF_KEYS.shortcuts]: 'off',
    });

    expect(store.getSnapshot()).toEqual({ theme: 'light', shortcuts: 'off' });
    expect(shown).toEqual(['light']);
  });

  it('keeps a change in the browser under a device-only key and tells the listeners', () => {
    const { store, browser, shown } = build();
    let heard = 0;
    const stop = store.subscribe(() => {
      heard += 1;
    });

    store.setTheme('dark');
    store.setShortcuts('off');
    stop();
    store.setShortcuts('on');

    expect(store.getSnapshot()).toEqual({ theme: 'dark', shortcuts: 'on' });
    expect(browser.getItem('altune-device-theme')).toBe('dark');
    expect(browser.getItem('altune-device-shortcuts')).toBe('on');
    expect(shown).toEqual(['system', 'dark']);
    expect(heard).toBe(HEARD_BEFORE_UNSUBSCRIBE);
  });

  it('starts from the defaults when the stored values are junk', () => {
    const { store } = build({
      [DEVICE_PREF_KEYS.theme]: '<script>',
      [DEVICE_PREF_KEYS.shortcuts]: '1',
    });

    expect(store.getSnapshot()).toEqual({ theme: 'system', shortcuts: 'on' });
  });

  it('starts from the defaults when the browser refuses every read', () => {
    const { store } = build({}, { failReads: true });

    expect(store.getSnapshot()).toEqual({ theme: 'system', shortcuts: 'on' });
  });

  it('still applies a change for this page when the browser refuses the write', () => {
    const { store, shown } = build({}, { failWrites: true });

    store.setShortcuts('off');
    store.setTheme('light');

    expect(store.getSnapshot()).toEqual({ theme: 'light', shortcuts: 'off' });
    expect(shown).toEqual(['system', 'light']);
  });
});
