import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { AppAuth } from '@shared/auth';
import type { SignInHealth } from '@features/account/core/signInHealth';
import type { RecoveryUnlockSource } from '@features/account/core/recoveryUnlockSource';
import type {
  AttemptLockout,
  AuthBrowser,
  AuthIntents,
  AuthPort,
} from '@features/account/ports/ports';

interface AuthPorts {
  auth: AppAuth;
  port: AuthPort;
  browser: AuthBrowser;
  lockout: AttemptLockout;
  recovery: RecoveryUnlockSource;
  intents: AuthIntents;
  health: SignInHealth;
}

const AuthPortContext = createContext<AuthPorts | null>(null);

interface SignInProviderProps extends AuthPorts {
  children: ReactNode;
}

export function SignInProvider({
  auth,
  port,
  browser,
  lockout,
  recovery,
  intents,
  health,
  children,
}: SignInProviderProps): ReactElement {
  const ports = { auth, port, browser, lockout, recovery, intents, health };
  return <AuthPortContext.Provider value={ports}>{children}</AuthPortContext.Provider>;
}

function useAuthPorts(): AuthPorts {
  const ports = use(AuthPortContext);
  if (ports === null) throw new Error('no auth port provided: mount SignInProvider');
  return ports;
}

export function useSignInAuth(): AppAuth {
  return useAuthPorts().auth;
}

export function useAuthPort(): AuthPort {
  return useAuthPorts().port;
}

export function useAuthBrowser(): AuthBrowser {
  return useAuthPorts().browser;
}

export function useAttemptLockout(): AttemptLockout {
  return useAuthPorts().lockout;
}

export function useRecoveryUnlock(): RecoveryUnlockSource {
  return useAuthPorts().recovery;
}

export function useSignInHealth(): SignInHealth {
  return useAuthPorts().health;
}

export function useAuthIntents(): AuthIntents {
  return useAuthPorts().intents;
}
