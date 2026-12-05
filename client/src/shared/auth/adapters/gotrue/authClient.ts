import type { AuthClient } from '@shared/auth/adapters/gotrue/authActions';
import { fetchWithinAuthDeadline } from '@shared/auth/adapters/gotrue/authFetch';
import type { AuthFetch } from '@shared/auth/adapters/gotrue/authFetch';
import { createClient, GOTRUE_PLACEHOLDER_APIKEY } from '@shared/auth/adapters/gotrue/sdk';
import { createAuthStorage } from '@shared/auth/adapters/storage/authStorage';
import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';

interface AuthClientConfig {
  url: string | undefined;
}

interface AuthClientParts {
  storage: AuthStorage;
  fetch: AuthFetch;
}

function requiredEnv(value: string | undefined, name: string): string {
  if (value == null || value === '') {
    throw new Error(`Missing required environment variable ${name}`);
  }
  return value;
}

export function appAuthParts(): AuthClientParts {
  return { storage: createAuthStorage(), fetch: (input, init) => fetch(input, init) };
}

const FIRST_DOT_ONWARD = /\..*$/;

function persistedSessionKeyUsersAlreadyHold(url: string): string {
  return `sb-${new URL(url).hostname.replace(FIRST_DOT_ONWARD, '')}-auth-token`;
}

const SESSION_POLICY = {
  persistSession: true,
  autoRefreshToken: true,
  detectSessionInUrl: false,
  flowType: 'pkce',
} as const;

function goTrueAuth(url: string, parts: AuthClientParts): AuthClient['auth'] {
  const auth = { ...SESSION_POLICY, storage: parts.storage };
  const transport = { fetch: fetchWithinAuthDeadline(parts.fetch) };
  return createClient(url, GOTRUE_PLACEHOLDER_APIKEY, { auth, global: transport }).auth;
}

export function createAuthClient(config: AuthClientConfig, parts: AuthClientParts): AuthClient {
  const url = requiredEnv(config.url, 'EXPO_PUBLIC_AUTH_URL');
  const storageKey = persistedSessionKeyUsersAlreadyHold(url);
  const auth = goTrueAuth(url, parts);
  return { auth, clearPersistedSession: () => parts.storage.removeItem(storageKey) };
}
