import { createClient, placeholderApiKey, type GoTrueClient } from "./gotrue/sdk";
import type { ClientConfig } from "./config";

export const persistedSessionStorageKey = "overseer-supabase-auth";

export function createGoTrueClient(cfg: ClientConfig): GoTrueClient {
  return createClient(cfg.authUrl, placeholderApiKey, {
    auth: {
      persistSession: true,
      autoRefreshToken: true,
      storageKey: persistedSessionStorageKey,
    },
  });
}

export async function accessToken(auth: GoTrueClient): Promise<string | null> {
  const { data } = await auth.auth.getSession();
  return data.session?.access_token ?? null;
}

export async function refreshedToken(auth: GoTrueClient): Promise<string | null> {
  const { data, error } = await auth.auth.refreshSession();
  if (error) return null;
  return data.session?.access_token ?? null;
}
