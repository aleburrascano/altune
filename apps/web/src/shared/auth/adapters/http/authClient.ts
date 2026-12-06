import { createAuthApi } from '@shared/auth/adapters/http/authApi';
import { fetchWithinAuthDeadline } from '@shared/auth/adapters/http/authFetch';
import { createAuthStorage } from '@shared/auth/adapters/storage/authStorage';
import type { AuthFetch } from '@shared/auth/ports/authFetch';
import type { AuthSource } from '@shared/auth/ports/authSource';
import type { AuthStorage } from '@shared/auth/ports/authStorage';

const FIRST_DOT_ONWARD = /\..*$/;

export interface AuthClientConfig {
  readonly origin: string;
}

export interface AuthClientParts {
  readonly storage: AuthStorage;
  readonly fetch: AuthFetch;
}

export function appAuthParts(): AuthClientParts {
  return {
    storage: createAuthStorage(),
    fetch: (input, init) => fetch(input, init),
  };
}

function sessionStorageKey(origin: string): string {
  return `altune-auth-session-${new URL(origin).hostname.replace(FIRST_DOT_ONWARD, '')}`;
}

export function createAuthClient(config: AuthClientConfig, parts: AuthClientParts): AuthSource {
  return createAuthApi(
    { url: config.origin, storageKey: sessionStorageKey(config.origin) },
    { storage: parts.storage, fetch: fetchWithinAuthDeadline(parts.fetch) },
  );
}
