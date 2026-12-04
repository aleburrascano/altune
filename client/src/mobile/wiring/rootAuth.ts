import { appAuthParts, createAppAuth, createAuthClient, type AppAuth } from '@shared/auth';

interface RootAuthEnv {
  url: string | undefined;
  anonKey: string | undefined;
}

export function createRootAuth(env: RootAuthEnv): AppAuth {
  return createAppAuth(createAuthClient(env, appAuthParts()));
}
