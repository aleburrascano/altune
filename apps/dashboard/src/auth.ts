import { createAuthApi, type AuthApi } from "./authApi";
import type { ClientConfig } from "./config";

const sessionStorageKey = "overseer-auth-session";

export function createAuthClient(cfg: ClientConfig): AuthApi {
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
