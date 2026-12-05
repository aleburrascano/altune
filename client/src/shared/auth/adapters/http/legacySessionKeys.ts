import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';
import { warn } from '@shared/log';

const FIRST_DOT_ONWARD = /\..*$/;
const VERIFIER_SUFFIX = '-code-verifier';

const LEGACY_RECOVERY_MARK = /\/recovery$/;
const RECOVERY_MARK = '/PASSWORD_RECOVERY';

interface KeyMove {
  from: string;
  to: string;
  convert: (held: string) => string | null;
}

function legacySessionKey(url: string): string {
  return `sb-${new URL(url).hostname.replace(FIRST_DOT_ONWARD, '')}-auth-token`;
}

function keepAsIs(held: string): string {
  return held;
}

function convertVerifier(held: string): string | null {
  try {
    const stored: unknown = JSON.parse(held);
    if (typeof stored !== 'string' || stored === '') return null;
    return stored.replace(LEGACY_RECOVERY_MARK, RECOVERY_MARK);
  } catch (error) {
    warn('[auth] dropped a sign-in code verifier it could not read', errorName(error));
    return null;
  }
}

function errorName(error: unknown): string {
  return error instanceof Error ? error.name : 'unknown';
}

async function moveKey(storage: AuthStorage, { from, to, convert }: KeyMove): Promise<void> {
  const held = await storage.getItem(from);
  if (held === null) return;
  const converted = convert(held);
  if (converted !== null && (await storage.getItem(to)) === null) {
    await storage.setItem(to, converted);
  }
  await storage.removeItem(from);
}

async function moveAll(storage: AuthStorage, moves: readonly KeyMove[]): Promise<void> {
  const results = await Promise.allSettled(moves.map((move) => moveKey(storage, move)));
  for (const settled of results) {
    if (settled.status === 'rejected') {
      warn('[auth] moving the stored session to its new key failed', settled.reason);
    }
  }
}

export function migratingLegacySessionKeys(
  storage: AuthStorage,
  url: string,
  storageKey: string,
): AuthStorage {
  const legacy = legacySessionKey(url);
  const moves: readonly KeyMove[] = [
    { from: legacy, to: storageKey, convert: keepAsIs },
    {
      from: `${legacy}${VERIFIER_SUFFIX}`,
      to: `${storageKey}${VERIFIER_SUFFIX}`,
      convert: convertVerifier,
    },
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
