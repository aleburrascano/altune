import { createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import type { Telemetry } from '@shared/telemetry/ports/telemetry';

const SILENT_TELEMETRY: Telemetry = {
  record: () => undefined,
  recordScreenView: () => undefined,
  reportClientError: () => undefined,
  setOwner: () => undefined,
  signOut: () => undefined,
  flush: () => Promise.resolve(),
  dispose: () => undefined,
};

const TelemetryContext = createContext<Telemetry>(SILENT_TELEMETRY);

interface TelemetryProviderProps {
  telemetry: Telemetry;
  children: ReactNode;
}

export function TelemetryProvider({ telemetry, children }: TelemetryProviderProps) {
  return <TelemetryContext.Provider value={telemetry}>{children}</TelemetryContext.Provider>;
}

export function useTelemetry(): Telemetry {
  return useContext(TelemetryContext);
}
