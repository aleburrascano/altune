import * as SecureStore from 'expo-secure-store';

const {
  __secureStore,
}: {
  __secureStore: {
    read(key: string): string | undefined;
    failNext(op: string, e?: Error): void;
    optionsOf(op: 'get' | 'set' | 'delete'): unknown[];
  };
} = require('expo-secure-store');

describe('secure-store double', () => {
  it('round-trips a token', async () => {
    await SecureStore.setItemAsync('session', 'token-abc');
    await expect(SecureStore.getItemAsync('session')).resolves.toBe('token-abc');
  });

  it('returns null for an absent key rather than throwing', async () => {
    await expect(SecureStore.getItemAsync('missing')).resolves.toBeNull();
  });

  it('injects a keychain failure', async () => {
    __secureStore.failNext('set', new Error('keychain unavailable'));
    await expect(SecureStore.setItemAsync('session', 'token')).rejects.toThrow(
      'keychain unavailable',
    );
    expect(__secureStore.read('session')).toBeUndefined();
  });

  it('records the options each call was made with', async () => {
    const options = { keychainAccessible: SecureStore.AFTER_FIRST_UNLOCK };
    await SecureStore.setItemAsync('session', 'token', options);
    await SecureStore.getItemAsync('session');
    await SecureStore.deleteItemAsync('session', options);

    expect(__secureStore.optionsOf('set')).toEqual([options]);
    expect(__secureStore.optionsOf('get')).toEqual([undefined]);
    expect(__secureStore.optionsOf('delete')).toEqual([options]);
  });
});
