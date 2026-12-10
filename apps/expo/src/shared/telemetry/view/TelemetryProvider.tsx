import { createContext, use, type ReactNode } from 'react';

import type { Telemetry } from '@shared/telemetry';

export type UiTelemetry = Pick<
  Telemetry,
  'recordUserAction' | 'recordFailureShown' | 'reportClientError'
>;

const SILENT_UI_TELEMETRY: UiTelemetry = {
  recordUserAction: () => undefined,
  recordFailureShown: () => undefined,
  reportClientError: () => undefined,
};

const TelemetryContext = createContext<Telemetry | null>(null);

interface TelemetryProviderProps {
  telemetry: Telemetry;
  children: ReactNode;
}

export function TelemetryProvider({ telemetry, children }: TelemetryProviderProps) {
  return <TelemetryContext.Provider value={telemetry}>{children}</TelemetryContext.Provider>;
}

export function useTelemetry(): Telemetry {
  const telemetry = use(TelemetryContext);
  if (telemetry === null) {
    throw new Error('useTelemetry needs a TelemetryProvider above it');
  }
  return telemetry;
}

export function useUiTelemetry(): UiTelemetry {
  return use(TelemetryContext) ?? SILENT_UI_TELEMETRY;
}
