import { createJourneyBook } from '@shared/telemetry/core/journeyBook';
import type { Telemetry } from '@shared/telemetry/ports/telemetry';
import type { ReactNode } from 'react';
import { createContext, useContext } from 'react';

const SILENT_TELEMETRY: Telemetry = {
  journeyEnv: { nowMs: () => 0, newCorrelationId: () => 'silent' },
  journeys: createJourneyBook(),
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
