import type { PrefsStorage } from '@shared/devicePrefs/ports/devicePorts';
import { warn } from '@shared/log';

export type BrowserStorageSource = () => Storage | undefined;

function browserStorage(): Storage | undefined {
  try {
    return window.localStorage;
  } catch (error) {
    warn('[devicePrefs] browser storage is not available', error);
    return undefined;
  }
}

export function createLocalPrefsStorage(
  source: BrowserStorageSource = browserStorage,
): PrefsStorage {
  const held = new Map<string, string>();
  return {
    read(key) {
      const remembered = held.get(key);
      if (remembered !== undefined) return remembered;
      try {
        return source()?.getItem(key) ?? null;
      } catch (error) {
        warn('[devicePrefs] reading a device setting failed', error);
        return null;
      }
    },
    write(key, value) {
      held.set(key, value);
      try {
        source()?.setItem(key, value);
      } catch (error) {
        warn('[devicePrefs] saving a device setting failed; it lasts until the page closes', error);
      }
    },
  };
}
