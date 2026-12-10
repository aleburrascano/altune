import type { AuthApi } from '@shared/auth/adapters/http/auth/api/types';
import type { AuthSource } from '@shared/auth/ports/authSource';

interface PasswordChange {
  password: string;
}

export interface AuthClient {
  readonly auth: AuthApi;
  clearPersistedSession(): Promise<void>;
  isRenewing(): boolean;
}

export interface AppAuth {
  readonly auth: AuthApi;
  readonly source: AuthSource;
  signInWithPassword(
    ...args: Parameters<AuthApi['signInWithPassword']>
  ): ReturnType<AuthApi['signInWithPassword']>;
  signUp(...args: Parameters<AuthApi['signUp']>): ReturnType<AuthApi['signUp']>;
  requestPasswordReset(
    ...args: Parameters<AuthApi['resetPasswordForEmail']>
  ): ReturnType<AuthApi['resetPasswordForEmail']>;
  updatePassword(attributes: PasswordChange): ReturnType<AuthApi['updateUser']>;
  signOutOtherSessions(): ReturnType<AuthApi['signOut']>;
  startOAuth(
    ...args: Parameters<AuthApi['signInWithOAuth']>
  ): ReturnType<AuthApi['signInWithOAuth']>;
  authIntentClient(): Pick<AuthApi, 'exchangeCodeForSession' | 'verifyOtp' | 'getSession'>;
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
      isRenewing: () => client.isRenewing(),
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
