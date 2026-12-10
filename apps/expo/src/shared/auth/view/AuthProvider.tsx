import { createContext, use, type ReactNode } from 'react';

import type { AuthSource } from '@shared/auth/ports/authSource';
import type { SessionExpiry } from '@shared/auth/core/sessionExpired';

export interface AuthServices {
  readonly source: AuthSource;
  readonly expiry: SessionExpiry;
}

const AuthContext = createContext<AuthServices | null>(null);

interface AuthProviderProps extends AuthServices {
  children: ReactNode;
}

export function AuthProvider({ source, expiry, children }: AuthProviderProps) {
  return <AuthContext.Provider value={{ source, expiry }}>{children}</AuthContext.Provider>;
}

export function useAuthServices(): AuthServices {
  const services = use(AuthContext);
  if (services === null) throw new Error('useAuthServices needs an AuthProvider above it');
  return services;
}
