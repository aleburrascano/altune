import type { createAuthClient } from '@shared/auth';

type AuthClientConfig = Parameters<typeof createAuthClient>[0];

function fixtureEnv(name: string, value: unknown): string {
  if (typeof value !== 'string') throw new Error(`jest/setup-env.js did not set ${name}`);
  return value;
}

export function appAuthConfig(): AuthClientConfig {
  return {
    url: fixtureEnv('EXPO_PUBLIC_AUTH_URL', process.env.EXPO_PUBLIC_AUTH_URL),
  };
}
