import type { ApiClient } from '@shared/apiClient';
import { randomUuid, systemRandom } from '@shared/id';
import { wallNow } from '@shared/timing';
import { warn } from '@shared/log';
import { eventPath } from '@shared/telemetry/core/eventRoute';
import type { SendEvent, TelemetryClock, TelemetryDeps } from '@shared/telemetry/ports/telemetry';
import { createTelemetry } from '@shared/telemetry/shell/telemetry';

const systemDeps: Omit<TelemetryDeps, 'store' | 'send' | 'session' | 'appVersion' | 'appState'> = {
  clock: {
    now: wallNow,
    tick: () => performance.now(),
    random: systemRandom,
    newId: () => randomUuid(),
  },
  log: { warn },
};

export function createTelemetrySender({ apiFetch }: Pick<ApiClient, 'apiFetch'>): SendEvent {
  return async (event) => {
    await apiFetch(eventPath(event), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(event),
    });
  };
}

type AppTelemetryOverrides = Partial<Omit<TelemetryDeps, 'clock' | 'store' | 'session'>> & {
  store: TelemetryDeps['store'];
  send: TelemetryDeps['send'];
  session: TelemetryDeps['session'];
  appVersion: TelemetryDeps['appVersion'];
  appState: TelemetryDeps['appState'];
  clock?: Partial<TelemetryClock>;
};

export function createAppTelemetry(overrides: AppTelemetryOverrides) {
  const { clock, ...rest } = overrides;
  return createTelemetry({ ...systemDeps, ...rest, clock: { ...systemDeps.clock, ...clock } });
}
