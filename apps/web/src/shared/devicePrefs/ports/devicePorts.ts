import type {
  DevicePrefs,
  ShortcutsPreference,
  ThemePreference,
} from '@shared/devicePrefs/core/prefs';

export interface DevicePrefsStore {
  getSnapshot: () => DevicePrefs;
  subscribe: (listener: () => void) => () => void;
  setTheme: (theme: ThemePreference) => void;
  setShortcuts: (shortcuts: ShortcutsPreference) => void;
}

export interface PrefsStorage {
  read(key: string): string | null;
  write(key: string, value: string): void;
}

export interface ThemeSink {
  show(theme: ThemePreference): void;
}
