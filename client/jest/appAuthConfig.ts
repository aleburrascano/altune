import type { createAuthClient } from '@shared/auth';

type AuthClientConfig = Parameters<typeof createAuthClient>[0];

export function appAuthConfig(): AuthClientConfig {
  return {
    url: process.env.EXPO_PUBLIC_SUPABASE_URL,
    anonKey: process.env.EXPO_PUBLIC_SUPABASE_ANON_KEY,
  };
}
