import { createPkcePair } from '@shared/auth/adapters/crypto/pkce';
import { createAuthApi } from '@shared/auth/adapters/http/api/create';
import { fetchWithinAuthDeadline } from '@shared/auth/adapters/http/deadline';
import { createAuthStorage } from '@shared/auth/adapters/storage/authStorage';
import type { AuthSource } from '@shared/auth/ports/authSource';
import type { AuthStorage } from '@shared/auth/ports/authStorage';
import type { AuthFetch } from '@shared/auth/ports/fetch';
import type { CreatePkcePair } from '@shared/auth/ports/pkce';
import type { SessionObserver } from '@shared/auth/ports/sessionObserver';
import { NO_OBSERVER } from '@shared/auth/ports/sessionObserver';

const FIRST_DOT_ONWARD = /\..*$/;

export interface AuthClientConfig {
  readonly origin: string;
}

export interface AuthClientParts {
  readonly storage: AuthStorage;
  readonly fetch: AuthFetch;
  readonly createPkcePair?: CreatePkcePair;
  readonly navigate?: (url: string) => void;
  readonly observer?: SessionObserver;
}

export function appAuthParts(): AuthClientParts {
  return {
    storage: createAuthStorage(),
    fetch: (input, init) => fetch(input, init),
  };
}

function browserNavigate(url: string): void {
  window.location.assign(url);
}

function sessionStorageKey(origin: string): string {
  return `altune-auth-session-${new URL(origin).hostname.replace(FIRST_DOT_ONWARD, '')}`;
}

export function createAuthClient(config: AuthClientConfig, parts: AuthClientParts): AuthSource {
  return createAuthApi(
    { url: config.origin, storageKey: sessionStorageKey(config.origin) },
    {
      storage: parts.storage,
      fetch: fetchWithinAuthDeadline(parts.fetch),
      createPkcePair: parts.createPkcePair ?? createPkcePair,
      navigate: parts.navigate ?? browserNavigate,
      observer: parts.observer ?? NO_OBSERVER,
    },
  );
}
