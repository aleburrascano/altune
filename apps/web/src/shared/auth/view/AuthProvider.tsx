import { createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import type { AuthSource } from '@shared/auth/ports/authSource';

const AuthContext = createContext<AuthSource | null>(null);

interface AuthProviderProps {
  source: AuthSource;
  children: ReactNode;
}

export function AuthProvider({ source, children }: AuthProviderProps) {
  return <AuthContext.Provider value={source}>{children}</AuthContext.Provider>;
}

export function useAuthSource(): AuthSource {
  const source = useContext(AuthContext);
  if (source === null) throw new Error('useAuthSource needs an AuthProvider above it');
  return source;
}
