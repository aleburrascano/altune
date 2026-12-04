import type { UserId } from '@shared/catalog';
import type { ClientEvent } from '@shared/telemetry/core/operationalEvent';
import type { OutboxEntry } from '@shared/telemetry/core/outboxEntries';

export interface TelemetryClock {
  now: () => number;
  tick: () => number;
  random: () => number;
  newId: () => string;
}

export type SendEvent = (event: ClientEvent) => Promise<void>;

export interface OutboxStore {
  load: () => OutboxEntry[];
  save: (entries: readonly OutboxEntry[]) => void;
}

export interface TelemetryAppState {
  isActive: () => boolean;
  subscribe: (listener: (status: string) => void) => () => void;
}

export interface TelemetryLog {
  warn: (message: string, ...details: readonly unknown[]) => void;
}

export interface TelemetrySession {
  onSignOut: (listener: () => void) => () => void;
  onIdentityChange: (listener: (userId: UserId | null) => void) => () => void;
}

export interface TelemetryDeps {
  clock: TelemetryClock;
  send: SendEvent;
  store: OutboxStore;
  appState: TelemetryAppState;
  session: TelemetrySession;
  log: TelemetryLog;
  appVersion: () => string;
}
