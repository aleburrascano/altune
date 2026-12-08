import {
  DEFAULT_DEVICE_PREFS,
  DEVICE_PREF_KEYS,
  shortcutsOf,
  themeOf,
} from '@shared/devicePrefs/core/prefs';
import type { DevicePrefs } from '@shared/devicePrefs/core/prefs';
import type {
  DevicePrefsStore,
  PrefsStorage,
  ThemeSink,
} from '@shared/devicePrefs/ports/devicePorts';

export interface DevicePrefsDeps {
  readonly storage: PrefsStorage;
  readonly theme: ThemeSink;
}

export function createDevicePrefs({ storage, theme }: DevicePrefsDeps): DevicePrefsStore {
  let current: DevicePrefs = {
    ...DEFAULT_DEVICE_PREFS,
    theme: themeOf(storage.read(DEVICE_PREF_KEYS.theme)),
    shortcuts: shortcutsOf(storage.read(DEVICE_PREF_KEYS.shortcuts)),
  };
  const listeners = new Set<() => void>();
  theme.show(current.theme);

  function change(next: DevicePrefs): void {
    current = next;
    listeners.forEach((listener) => {
      listener();
    });
  }

  return {
    getSnapshot: () => current,
    subscribe(listener) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    setTheme(choice) {
      storage.write(DEVICE_PREF_KEYS.theme, choice);
      theme.show(choice);
      change({ ...current, theme: choice });
    },
    setShortcuts(choice) {
      storage.write(DEVICE_PREF_KEYS.shortcuts, choice);
      change({ ...current, shortcuts: choice });
    },
  };
}
