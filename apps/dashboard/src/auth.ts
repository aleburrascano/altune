import { createAuthApi, type AuthApi } from "./authApi";
import { moveLegacySession, sessionStorageKey } from "./legacySessionKey";
import type { ClientConfig } from "./config";

export function createAuthClient(cfg: ClientConfig): AuthApi {
  moveLegacySession(window.localStorage);
  return createAuthApi({
    url: cfg.authUrl,
    storageKey: sessionStorageKey,
    storage: window.localStorage,
    fetch: (input, init) => fetch(input, init),
    nowMs: () => Date.now(),
  });
}

export async function accessToken(auth: AuthApi): Promise<string | null> {
  const { data } = await auth.getSession();
  return data.session?.access_token ?? null;
}

export async function refreshedToken(auth: AuthApi): Promise<string | null> {
  const { data, error } = await auth.refreshSession();
  if (error) return null;
  return data.session?.access_token ?? null;
}
