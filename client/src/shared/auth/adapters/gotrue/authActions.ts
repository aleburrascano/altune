import type { GoTrueAuth } from '@shared/auth/adapters/gotrue/sdk';
import type { AuthSource } from '@shared/auth/ports/authSource';

interface PasswordChange {
  password: string;
}

export interface AuthClient {
  readonly auth: GoTrueAuth;
  clearPersistedSession(): Promise<void>;
}

export interface AppAuth {
  readonly auth: GoTrueAuth;
  readonly source: AuthSource;
  signInWithPassword(
    ...args: Parameters<GoTrueAuth['signInWithPassword']>
  ): ReturnType<GoTrueAuth['signInWithPassword']>;
  signUp(...args: Parameters<GoTrueAuth['signUp']>): ReturnType<GoTrueAuth['signUp']>;
  requestPasswordReset(
    ...args: Parameters<GoTrueAuth['resetPasswordForEmail']>
  ): ReturnType<GoTrueAuth['resetPasswordForEmail']>;
  updatePassword(attributes: PasswordChange): ReturnType<GoTrueAuth['updateUser']>;
  signOutOtherSessions(): ReturnType<GoTrueAuth['signOut']>;
  startOAuth(
    ...args: Parameters<GoTrueAuth['signInWithOAuth']>
  ): ReturnType<GoTrueAuth['signInWithOAuth']>;
  authIntentClient(): Pick<GoTrueAuth, 'exchangeCodeForSession' | 'verifyOtp' | 'getSession'>;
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
