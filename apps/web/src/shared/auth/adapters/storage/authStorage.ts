import type { AuthStorage } from '@shared/auth/ports/authStorage';
import { warn } from '@shared/log';

export type BrowserStorageSource = () => Storage | undefined;

function browserStorage(): Storage | undefined {
  try {
    return window.localStorage;
  } catch (error) {
    warn('[auth] browser storage is not available', error);
    return undefined;
  }
}

function tryWrite(storage: Storage, key: string, value: string): boolean {
  try {
    storage.setItem(key, value);
    return true;
  } catch (error) {
    warn('[auth] browser storage write failed', error);
    return false;
  }
}

export function createAuthStorage(source: BrowserStorageSource = browserStorage): AuthStorage {
  const fallback = new Map<string, string>();

  return {
    getItem(key) {
      const held = fallback.get(key);
      if (held !== undefined) return Promise.resolve(held);
      try {
        return Promise.resolve(source()?.getItem(key) ?? null);
      } catch (error) {
        warn('[auth] browser storage read failed', error);
        return Promise.resolve(null);
      }
    },

    setItem(key, value) {
      const storage = source();
      if (storage !== undefined && tryWrite(storage, key, value)) fallback.delete(key);
      else fallback.set(key, value);
      return Promise.resolve();
    },

    removeItem(key) {
      fallback.delete(key);
      try {
        source()?.removeItem(key);
      } catch (error) {
        warn('[auth] browser storage remove failed', error);
      }
      return Promise.resolve();
    },
  };
}
