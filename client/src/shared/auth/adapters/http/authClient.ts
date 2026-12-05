import { createAuthApi } from '@shared/auth/adapters/http/authApi';
import type { AuthClient } from '@shared/auth/adapters/http/authActions';
import { fetchWithinAuthDeadline } from '@shared/auth/adapters/http/authFetch';
import type { AuthFetch } from '@shared/auth/adapters/http/authFetch';
import { migratingLegacySessionKeys } from '@shared/auth/adapters/http/legacySessionKeys';
import { navigateToProvider } from '@shared/auth/adapters/http/providerRedirect';
import { createAuthStorage } from '@shared/auth/adapters/storage/authStorage';
import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';

interface AuthClientConfig {
  url: string | undefined;
}

interface AuthClientParts {
  storage: AuthStorage;
  fetch: AuthFetch;
  navigate?: (url: string) => void;
}

function requiredEnv(value: string | undefined, name: string): string {
  if (value == null || value === '') {
    throw new Error(`Missing required environment variable ${name}`);
  }
  return value;
}

export function appAuthParts(): AuthClientParts {
  return {
    storage: createAuthStorage(),
    fetch: (input, init) => fetch(input, init),
    navigate: navigateToProvider,
  };
}

const FIRST_DOT_ONWARD = /\..*$/;

function sessionStorageKey(url: string): string {
  return `altune-auth-session-${new URL(url).hostname.replace(FIRST_DOT_ONWARD, '')}`;
}

export function createAuthClient(config: AuthClientConfig, parts: AuthClientParts): AuthClient {
  const url = requiredEnv(config.url, 'EXPO_PUBLIC_AUTH_URL');
  const storageKey = sessionStorageKey(url);
  const storage = migratingLegacySessionKeys(parts.storage, url, storageKey);
  const auth = createAuthApi(
    { url, storageKey },
    {
      storage,
      fetch: fetchWithinAuthDeadline(parts.fetch),
      navigate: parts.navigate ?? navigateToProvider,
    },
  );
  return { auth, clearPersistedSession: () => storage.removeItem(storageKey) };
}
