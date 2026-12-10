import type { ReactElement, ReactNode } from 'react';

import { AuthPortContext, type AuthPorts } from '@features/account/view/authPorts';

export {
  useAttemptLockout,
  useAuthBrowser,
  useAuthIntents,
  useAuthPort,
  useRecoveryUnlock,
  useSignInAuth,
  useSignInHealth,
} from '@features/account/view/authPorts';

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
