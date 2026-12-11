export { createThemeRoot } from '@shared/devicePrefs/adapters/browser/themeRoot';
export type { BrowserStorageSource } from '@shared/devicePrefs/adapters/storage/localPrefsStorage';
export { createLocalPrefsStorage } from '@shared/devicePrefs/adapters/storage/localPrefsStorage';
export type {
  DevicePrefs,
  ShortcutsPreference,
  ThemePreference,
} from '@shared/devicePrefs/core/prefs';
export {
  DEFAULT_DEVICE_PREFS,
  DEVICE_PREF_KEYS,
  SHORTCUT_CHOICES,
  THEME_CHOICES,
} from '@shared/devicePrefs/core/prefs';
export type {
  DevicePrefsStore,
  PrefsStorage,
  ThemeSink,
} from '@shared/devicePrefs/ports/devicePorts';
export { createDevicePrefs } from '@shared/devicePrefs/shell/devicePrefs';
export {
  DevicePrefsProvider,
  useDevicePrefs,
  useDevicePrefsStore,
} from '@shared/devicePrefs/view/DevicePrefsProvider';
