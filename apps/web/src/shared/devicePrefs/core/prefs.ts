export type ThemePreference = 'system' | 'light' | 'dark';

export type ShortcutsPreference = 'on' | 'off';

export interface DevicePrefs {
  readonly theme: ThemePreference;
  readonly shortcuts: ShortcutsPreference;
}

export const THEME_CHOICES: readonly ThemePreference[] = ['system', 'light', 'dark'];

export const SHORTCUT_CHOICES: readonly ShortcutsPreference[] = ['on', 'off'];

export const DEFAULT_DEVICE_PREFS: DevicePrefs = { theme: 'system', shortcuts: 'on' };

export const DEVICE_PREF_KEYS = {
  theme: 'altune-device-theme',
  shortcuts: 'altune-device-shortcuts',
} as const;

function choiceOf<T extends string>(raw: string | null, choices: readonly T[], fallback: T): T {
  return choices.find((choice) => choice === raw) ?? fallback;
}

export function themeOf(raw: string | null): ThemePreference {
  return choiceOf(raw, THEME_CHOICES, DEFAULT_DEVICE_PREFS.theme);
}

export function shortcutsOf(raw: string | null): ShortcutsPreference {
  return choiceOf(raw, SHORTCUT_CHOICES, DEFAULT_DEVICE_PREFS.shortcuts);
}
