import type { BuiltEvent } from '@shared/telemetry/core/events';
import { toWire } from '@shared/telemetry/core/events';
import type { OutboxEntry } from '@shared/telemetry/core/outbox';
import {
  BATCH_SIZE,
  capOutbox,
  dedupeById,
  FLUSH_DELAY_MS,
  isOwnedBy,
  keepForOwner,
  keepOpen,
  MAX_DIAGNOSTIC_ENTRIES,
  MAX_ENTRIES,
  nextBatch,
  SAVE_DELAY_MS,
} from '@shared/telemetry/core/outbox';
import type { SendOutcome } from '@shared/telemetry/core/retry';
import { backoffMs, failureOf, flushAllowed, outcomeOfFailure } from '@shared/telemetry/core/retry';
import type {
  EventSender,
  OutboxStore,
  Scheduler,
  TelemetryClock,
  TelemetryLog,
} from '@shared/telemetry/ports/telemetry';

interface OutboxDeps {
  readonly clock: TelemetryClock;
  readonly scheduler: Scheduler;
  readonly sender: EventSender;
  readonly store: OutboxStore;
  readonly log: TelemetryLog;
}

export interface Outbox {
  readonly enqueue: (event: BuiltEvent, open: boolean) => void;
  readonly flush: () => Promise<void>;
  readonly persist: () => void;
  readonly setOwner: (owner: string | null) => void;
  readonly clear: () => void;
  readonly dispose: () => void;
}

export function createOutbox(deps: OutboxDeps): Outbox {
  const { clock, scheduler, sender, store, log } = deps;
  let queue: readonly OutboxEntry[] = [];
  let restored = false;
  let flushing: Promise<void> | null = null;
  let owner: string | null = null;
  let disposed = false;
  let failedPasses = 0;
  let retryAtMs = 0;
  let droppedAtCap = 0;
  let cancelRetry: (() => void) | null = null;
  let cancelDelay: (() => void) | null = null;
  let cancelSave: (() => void) | null = null;
  let unsaved = false;

  function capped(entries: readonly OutboxEntry[]): OutboxEntry[] {
    const kept = capOutbox(entries, MAX_ENTRIES, MAX_DIAGNOSTIC_ENTRIES);
    const dropped = entries.length - kept.length;
    if (dropped > 0) {
      droppedAtCap += dropped;
      log.warn(`[telemetry] dropped ${dropped} outbox entries at the cap (${droppedAtCap} so far)`);
    }
    return kept;
  }

  function restore(): void {
    if (restored) return;
    restored = true;
    queue = capped(dedupeById([...store.load(), ...queue]));
  }

  function persist(): void {
    cancelSave?.();
    cancelSave = null;
    if (!unsaved) return;
    unsaved = false;
    store.save(queue);
  }

  function commit(next: readonly OutboxEntry[]): void {
    queue = next;
    unsaved = true;
    if (cancelSave !== null) return;
    cancelSave = scheduler.after(SAVE_DELAY_MS, () => {
      cancelSave = null;
      persist();
    });
  }

  function stopTimers(): void {
    cancelRetry?.();
    cancelDelay?.();
    cancelRetry = null;
    cancelDelay = null;
    retryAtMs = 0;
  }

  function scheduleRetry(): void {
    cancelRetry?.();
    failedPasses += 1;
    const delay = backoffMs(failedPasses, clock.random());
    retryAtMs = clock.now() + delay;
    cancelRetry = scheduler.after(delay, () => {
      cancelRetry = null;
      retryAtMs = 0;
      void flush();
    });
    log.warn(`[telemetry] ${queue.length} events queued; retry ${failedPasses} in ${delay}ms`);
  }

  async function sendOne(entry: OutboxEntry): Promise<SendOutcome> {
    try {
      await sender.send(entry.event, entry.open ? 'open' : 'signed_in');
      return 'sent';
    } catch (error) {
      log.warn(`[telemetry] sending ${entry.event.type} failed`, error);
      return outcomeOfFailure(failureOf(error));
    }
  }

  async function pass(): Promise<void> {
    const attempted = new Set<string>();
    let retryable = false;
    let offline = false;
    while (!offline && !disposed) {
      const batch = nextBatch(
        queue.filter((entry) => isOwnedBy(entry, owner)),
        attempted,
        BATCH_SIZE,
      );
      if (batch.length === 0) break;
      for (const entry of batch) attempted.add(entry.event.event_id);
      const outcomes = await Promise.all(batch.map(sendOne));
      const done = new Set(
        batch
          .filter((_entry, index) => {
            const outcome = outcomes[index];
            return outcome === 'sent' || outcome === 'dropped';
          })
          .map((entry) => entry.event.event_id),
      );
      commit(queue.filter((entry) => !done.has(entry.event.event_id)));
      retryable =
        retryable || outcomes.some((outcome) => outcome === 'retry' || outcome === 'offline');
      offline = outcomes.includes('offline');
    }
    if (disposed) return;
    if (retryable && queue.length > 0) scheduleRetry();
    else {
      failedPasses = 0;
    }
  }

  function flush(): Promise<void> {
    restore();
    cancelDelay?.();
    cancelDelay = null;
    if (disposed || flushing !== null || queue.length === 0) return flushing ?? Promise.resolve();
    if (!flushAllowed(retryAtMs, clock.now())) return Promise.resolve();
    flushing = pass().finally(() => {
      flushing = null;
    });
    return flushing;
  }

  function enqueue(event: BuiltEvent, open: boolean): void {
    if (disposed) return;
    restore();
    const entry: OutboxEntry = {
      event: toWire(event, {
        event_id: clock.newId(),
        client_occurred_at: new Date(clock.now()).toISOString(),
      }),
      owner,
      open,
    };
    commit(capped(dedupeById([...queue, entry])));
    if (cancelDelay === null && cancelRetry === null) {
      cancelDelay = scheduler.after(FLUSH_DELAY_MS, () => {
        cancelDelay = null;
        void flush();
      });
    }
  }

  function setOwner(next: string | null): void {
    restore();
    owner = next;
    const kept = keepForOwner(queue, next);
    if (kept.length !== queue.length) commit(kept);
  }

  function clear(): void {
    restored = true;
    stopTimers();
    failedPasses = 0;
    commit(keepOpen(queue));
    persist();
  }

  function dispose(): void {
    disposed = true;
    stopTimers();
    persist();
  }

  return { enqueue, flush, persist, setOwner, clear, dispose };
}
