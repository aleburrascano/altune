import type { ClientErrorSource } from '@shared/telemetry/core/clientErrors';
import type { BuiltEvent, JourneyEnv, ScreenName, WireEvent } from '@shared/telemetry/core/events';
import type { JourneyBook } from '@shared/telemetry/core/journeyBook';
import type { OutboxEntry } from '@shared/telemetry/core/outbox';

export interface TelemetryClock {
  now(): number;
  monotonicNow(): number;
  random(): number;
  newId(): string;
}

export interface Scheduler {
  after(ms: number, run: () => void): () => void;
}

export type SendAccess = 'signed_in' | 'open';

export interface EventSender {
  send(event: WireEvent, access: SendAccess): Promise<void>;
}

export interface OutboxStore {
  load(): OutboxEntry[];
  save(entries: readonly OutboxEntry[]): void;
}

export interface PageLifecycle {
  onHidden(listener: () => void): () => void;
  onVisible(listener: () => void): () => void;
}

export interface TelemetryLog {
  warn(message: string, ...details: readonly unknown[]): void;
}

export interface Telemetry {
  readonly journeyEnv: JourneyEnv;
  readonly journeys: JourneyBook;
  readonly record: (event: BuiltEvent) => void;
  readonly recordScreenView: (screen: ScreenName) => void;
  readonly reportClientError: (error: unknown, source: ClientErrorSource) => void;
  readonly setOwner: (userId: string | null) => void;
  readonly signOut: () => void;
  readonly flush: () => Promise<void>;
  readonly dispose: () => void;
}

export interface TelemetryDeps {
  readonly clock: TelemetryClock;
  readonly scheduler: Scheduler;
  readonly sender: EventSender;
  readonly store: OutboxStore;
  readonly lifecycle: PageLifecycle;
  readonly log: TelemetryLog;
  readonly appVersion: string;
}
