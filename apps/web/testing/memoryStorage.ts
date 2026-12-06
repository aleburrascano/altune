import type { AuthStorage } from '@shared/auth';

export interface MemoryStorage extends AuthStorage {
  entries(): Readonly<Record<string, string>>;
}

export function memoryStorage(initial: Readonly<Record<string, string>> = {}): MemoryStorage {
  const held = new Map<string, string>(Object.entries(initial));
  return {
    getItem: (key) => Promise.resolve(held.get(key) ?? null),
    setItem: (key, value) => {
      held.set(key, value);
      return Promise.resolve();
    },
    removeItem: (key) => {
      held.delete(key);
      return Promise.resolve();
    },
    entries: () => Object.fromEntries(held),
  };
}
