import { createContext, use, type ReactNode } from 'react';

import type { SessionLifecycle } from '@shared/session/ports/sessionLifecycle';

const SessionLifecycleContext = createContext<SessionLifecycle | null>(null);

interface SessionLifecycleProviderProps {
  lifecycle: SessionLifecycle;
  children: ReactNode;
}

export function SessionLifecycleProvider({ lifecycle, children }: SessionLifecycleProviderProps) {
  return (
    <SessionLifecycleContext.Provider value={lifecycle}>
      {children}
    </SessionLifecycleContext.Provider>
  );
}

export function useSessionLifecycle(): SessionLifecycle {
  const lifecycle = use(SessionLifecycleContext);
  if (lifecycle === null) {
    throw new Error('useSessionLifecycle needs a SessionLifecycleProvider above it');
  }
  return lifecycle;
}
