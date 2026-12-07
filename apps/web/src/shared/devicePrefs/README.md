`devicePrefs` owns the settings that belong to this browser and never go to the server: the theme and whether the player's single-letter keyboard shortcuts are on.

A setting is stored in `localStorage` under a key that starts `altune-device-`, so a person who signs in elsewhere sees their own defaults. `createDevicePrefs({ storage, theme })` builds the one store; `DevicePrefsProvider` hands it to the views, and `useDevicePrefs()` reads it. A stored value the app does not know, or storage that is blocked, reads as the default (theme follows the system, shortcuts on); a write that storage refuses still applies until the page closes and is logged.

## Must not

- Hold a server-backed setting: the server owns those and a second copy here would drift.
- Read `localStorage` outside `adapters/storage/localPrefsStorage.ts`: it is the one home, so blocked storage is handled once.
- Leave the player's letter shortcuts without an off switch: a character key shortcut with no way to turn it off fails WCAG 2.2 SC 2.1.4, and a person who uses speech input or a screen reader triggers it by accident.
