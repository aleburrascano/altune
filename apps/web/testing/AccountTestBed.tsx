import type { OAuthJourneyStore, PendingOAuth } from '@features/account';
import { AccountProvider, createAccountFlows } from '@features/account';
import type { AuthSource } from '@shared/auth';
import { AuthProvider } from '@shared/auth';
import type { Telemetry } from '@shared/telemetry';
import { TelemetryProvider } from '@shared/telemetry';
import { recordingTelemetry } from '@testing/telemetryFakes';
import type { ReactNode } from 'react';

export function memoryOAuthJourneyStore(): OAuthJourneyStore {
  let held: PendingOAuth | null = null;
  return {
    save(pending) {
      held = pending;
      return Promise.resolve();
    },
    take() {
      const taken = held;
      held = null;
      return Promise.resolve(taken);
    },
  };
}

interface AccountTestBedProps {
  source: AuthSource;
  telemetry?: Telemetry;
  store?: OAuthJourneyStore;
  children: ReactNode;
}

export function AccountTestBed({
  source,
  telemetry = recordingTelemetry().telemetry,
  store = memoryOAuthJourneyStore(),
  children,
}: AccountTestBedProps) {
  return (
    <TelemetryProvider telemetry={telemetry}>
      <AuthProvider source={source}>
        <AccountProvider flows={createAccountFlows({ source, telemetry }, store)}>
          {children}
        </AccountProvider>
      </AuthProvider>
    </TelemetryProvider>
  );
}
