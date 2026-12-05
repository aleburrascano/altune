import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';
import { warn } from '@shared/log';

const FIRST_DOT_ONWARD = /\..*$/;
const VERIFIER_SUFFIX = '-code-verifier';

interface KeyMove {
  from: string;
  to: string;
}

function legacySessionKey(url: string): string {
  return `sb-${new URL(url).hostname.replace(FIRST_DOT_ONWARD, '')}-auth-token`;
}

async function moveKey(storage: AuthStorage, { from, to }: KeyMove): Promise<void> {
  const held = await storage.getItem(from);
  if (held === null) return;
  if ((await storage.getItem(to)) === null) await storage.setItem(to, held);
  await storage.removeItem(from);
}

async function moveAll(storage: AuthStorage, moves: readonly KeyMove[]): Promise<void> {
  try {
    for (const move of moves) await moveKey(storage, move);
  } catch (error) {
    warn('[auth] moving the stored session to its new key failed', error);
  }
}

export function migratingLegacySessionKeys(
  storage: AuthStorage,
  url: string,
  storageKey: string,
): AuthStorage {
  const legacy = legacySessionKey(url);
  const moves = [
    { from: legacy, to: storageKey },
    { from: `${legacy}${VERIFIER_SUFFIX}`, to: `${storageKey}${VERIFIER_SUFFIX}` },
  ];
  let migration: Promise<void> | undefined;
  function migrated(): Promise<void> {
    migration ??= moveAll(storage, moves);
    return migration;
  }
  return {
    getItem: async (key) => {
      await migrated();
      return storage.getItem(key);
    },
    setItem: async (key, value) => {
      await migrated();
      return storage.setItem(key, value);
    },
    removeItem: async (key) => {
      await migrated();
      return storage.removeItem(key);
    },
  };
}
