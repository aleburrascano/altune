import type { ReactNode } from 'react';
import { createContext, useContext, useEffect } from 'react';

export interface LaunchSignals {
  readonly firstFrame: () => void;
  readonly usable: () => void;
}

const SILENT_LAUNCH: LaunchSignals = { firstFrame: () => undefined, usable: () => undefined };

const LaunchContext = createContext<LaunchSignals>(SILENT_LAUNCH);

interface LaunchProviderProps {
  signals: LaunchSignals;
  children: ReactNode;
}

export function LaunchProvider({ signals, children }: LaunchProviderProps) {
  useEffect(() => {
    signals.firstFrame();
  }, [signals]);
  return <LaunchContext.Provider value={signals}>{children}</LaunchContext.Provider>;
}

export function useLaunchSignals(): LaunchSignals {
  return useContext(LaunchContext);
}
