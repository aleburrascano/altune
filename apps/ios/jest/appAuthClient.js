function keychainStorage() {
  const SecureStore = require('expo-secure-store');
  return {
    getItem: (key) => SecureStore.getItemAsync(key).catch(() => null),
    setItem: (key, value) => SecureStore.setItemAsync(key, value),
    removeItem: (key) => SecureStore.deleteItemAsync(key),
  };
}

function appLikeAuthClient() {
  const { createAuthClient } = require('@shared/auth');
  return createAuthClient(
    { url: process.env.EXPO_PUBLIC_AUTH_URL },
    {
      storage: keychainStorage(),
      fetch: (input, init) => fetch(input, init),
      navigate: () => undefined,
    },
  );
}

module.exports = { appLikeAuthClient };
