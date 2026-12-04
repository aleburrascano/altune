import type { SupabaseClient } from '@supabase/supabase-js';

import type { AuthSource } from '@shared/auth/ports/authSource';

type SupabaseAuth = SupabaseClient['auth'];

interface PasswordChange {
  password: string;
}

export interface AuthClient {
  readonly auth: SupabaseAuth;
  clearPersistedSession(): Promise<void>;
}

export interface AppAuth {
  readonly auth: SupabaseAuth;
  readonly source: AuthSource;
  signInWithPassword(
    ...args: Parameters<SupabaseAuth['signInWithPassword']>
  ): ReturnType<SupabaseAuth['signInWithPassword']>;
  signUp(...args: Parameters<SupabaseAuth['signUp']>): ReturnType<SupabaseAuth['signUp']>;
  requestPasswordReset(
    ...args: Parameters<SupabaseAuth['resetPasswordForEmail']>
  ): ReturnType<SupabaseAuth['resetPasswordForEmail']>;
  updatePassword(attributes: PasswordChange): ReturnType<SupabaseAuth['updateUser']>;
  signOutOtherSessions(): ReturnType<SupabaseAuth['signOut']>;
  startOAuth(
    ...args: Parameters<SupabaseAuth['signInWithOAuth']>
  ): ReturnType<SupabaseAuth['signInWithOAuth']>;
  authIntentClient(): Pick<SupabaseAuth, 'exchangeCodeForSession' | 'verifyOtp' | 'getSession'>;
}

export function createAppAuth(client: AuthClient): AppAuth {
  const { auth } = client;
  return {
    auth,
    source: {
      getSession: () => auth.getSession(),
      onAuthStateChange: (listener) => auth.onAuthStateChange(listener),
      signOut: (options) => auth.signOut(options),
      clearPersistedSession: () => client.clearPersistedSession(),
    },
    signInWithPassword: (...args) => auth.signInWithPassword(...args),
    signUp: (...args) => auth.signUp(...args),
    requestPasswordReset: (...args) => auth.resetPasswordForEmail(...args),
    updatePassword: (attributes) => auth.updateUser(attributes),
    signOutOtherSessions: () => auth.signOut({ scope: 'others' }),
    startOAuth: (...args) => auth.signInWithOAuth(...args),
    authIntentClient: () => auth,
  };
}
