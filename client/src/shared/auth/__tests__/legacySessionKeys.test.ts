import { migratingLegacySessionKeys } from '@shared/auth/adapters/http/legacySessionKeys';
import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';
import { flushPromises } from '@testing/flushPromises';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

const PROD_URL = 'https://altune.app';
const STAGING_URL = 'https://staging.altune.app';

interface Held {
  items: Map<string, string>;
  storage: AuthStorage;
}

function heldStorage(initial: Record<string, string>): Held {
  const items = new Map(Object.entries(initial));
  return {
    items,
    storage: {
      getItem: (key) => Promise.resolve(items.get(key) ?? null),
      setItem: (key, value) => Promise.resolve(void items.set(key, value)),
      removeItem: (key) => Promise.resolve(void items.delete(key)),
    },
  };
}

describe('migratingLegacySessionKeys', () => {
  it.each([
    [PROD_URL, 'sb-altune-auth-token', 'altune-auth-session-altune'],
    [STAGING_URL, 'sb-staging-auth-token', 'altune-auth-session-staging'],
  ])(
    'moves the session a person already holds on %s from %s to %s, so nobody is signed out',
    async (url, legacyKey, newKey) => {
      const { items, storage } = heldStorage({ [legacyKey]: 'stored-session' });

      const migrating = migratingLegacySessionKeys(storage, url, newKey);

      await expect(migrating.getItem(newKey)).resolves.toBe('stored-session');
      expect(items.has(legacyKey)).toBe(false);
    },
  );

  it('moves a half-finished sign-in code verifier in the format the new client reads', async () => {
    const { items, storage } = heldStorage({
      'sb-altune-auth-token-code-verifier': JSON.stringify('abc123'),
    });

    const migrating = migratingLegacySessionKeys(storage, PROD_URL, 'altune-auth-session-altune');

    await expect(migrating.getItem('altune-auth-session-altune-code-verifier')).resolves.toBe(
      'abc123',
    );
    expect(items.size).toBe(1);
  });

  it('turns the old recovery mark of a half-finished password reset into ours', async () => {
    const { storage } = heldStorage({
      'sb-altune-auth-token-code-verifier': JSON.stringify('abc123/recovery'),
    });

    const migrating = migratingLegacySessionKeys(storage, PROD_URL, 'altune-auth-session-altune');

    await expect(migrating.getItem('altune-auth-session-altune-code-verifier')).resolves.toBe(
      'abc123/PASSWORD_RECOVERY',
    );
  });

  it('drops a code verifier it cannot read instead of copying it', async () => {
    const logs = recordLogs();
    const { items, storage } = heldStorage({
      'sb-altune-auth-token-code-verifier': 'not json',
    });

    const migrating = migratingLegacySessionKeys(storage, PROD_URL, 'altune-auth-session-altune');

    await expect(migrating.getItem('altune-auth-session-altune-code-verifier')).resolves.toBeNull();
    expect(items.size).toBe(0);
    expect(logs.warnings.map(([message]) => message)).toContain(
      '[auth] dropped a sign-in code verifier it could not read',
    );
  });

  it('keeps the session under the new key and still deletes the old one when both exist', async () => {
    const { items, storage } = heldStorage({
      'sb-altune-auth-token': 'old-session',
      'altune-auth-session-altune': 'new-session',
    });

    const migrating = migratingLegacySessionKeys(storage, PROD_URL, 'altune-auth-session-altune');

    await expect(migrating.getItem('altune-auth-session-altune')).resolves.toBe('new-session');
    expect([...items.keys()]).toEqual(['altune-auth-session-altune']);
  });

  it('does nothing when there is no old key', async () => {
    const { items, storage } = heldStorage({ unrelated: 'value' });

    const migrating = migratingLegacySessionKeys(storage, PROD_URL, 'altune-auth-session-altune');
    await migrating.setItem('altune-auth-session-altune', 'fresh');

    expect([...items.keys()].sort()).toEqual(['altune-auth-session-altune', 'unrelated']);
  });

  it('moves once: a later removal of the new key is not undone by a second move', async () => {
    const { items, storage } = heldStorage({ 'sb-altune-auth-token': 'stored-session' });
    const migrating = migratingLegacySessionKeys(storage, PROD_URL, 'altune-auth-session-altune');
    await migrating.getItem('altune-auth-session-altune');

    await migrating.removeItem('altune-auth-session-altune');
    items.set('sb-altune-auth-token', 'written-by-an-older-tab');

    await expect(migrating.getItem('altune-auth-session-altune')).resolves.toBeNull();
  });

  it('still moves the session before the first read when only the verifier key fails', async () => {
    const logs = recordLogs();
    const { storage } = heldStorage({
      'sb-altune-auth-token': 'stored-session',
      'sb-altune-auth-token-code-verifier': JSON.stringify('abc123'),
    });
    const slowSession: AuthStorage = {
      ...storage,
      getItem: async (key) => {
        if (key === 'sb-altune-auth-token-code-verifier') throw new Error('keychain locked');
        await flushPromises();
        return storage.getItem(key);
      },
    };

    const migrating = migratingLegacySessionKeys(
      slowSession,
      PROD_URL,
      'altune-auth-session-altune',
    );

    await expect(migrating.getItem('altune-auth-session-altune')).resolves.toBe('stored-session');
    expect(logs.warnings).toHaveLength(1);
  });

  it('warns and carries on signed out when the old key cannot be read', async () => {
    const logs = recordLogs();
    const { storage } = heldStorage({});
    const failing: AuthStorage = {
      ...storage,
      getItem: () => Promise.reject(new Error('keychain locked')),
    };

    const migrating = migratingLegacySessionKeys(failing, PROD_URL, 'altune-auth-session-altune');
    await migrating.setItem('altune-auth-session-altune', 'fresh');

    expect(logs.warnings.map(([message]) => message)).toContain(
      '[auth] moving the stored session to its new key failed',
    );
  });
});
