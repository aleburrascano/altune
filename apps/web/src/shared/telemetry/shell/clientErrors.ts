import { buildClientError } from '@generated/events.generated';
import type { ClientErrorPayload, ClientErrorSource } from '@shared/telemetry/core/clientErrors';
import {
  clientErrorPayload,
  DEDUPE_WINDOW_MS,
  dedupeKey,
  factsOf,
  isInsideWindow,
  isReported,
  kindOfError,
  MAX_TRACKED_ERRORS,
} from '@shared/telemetry/core/clientErrors';
import type { BuiltEvent } from '@shared/telemetry/core/events';
import type { Scheduler, TelemetryClock } from '@shared/telemetry/ports/telemetry';

interface ReporterDeps {
  readonly clock: TelemetryClock;
  readonly scheduler: Scheduler;
  readonly appVersion: string;
  readonly enqueue: (event: BuiltEvent) => void;
}

interface Seen {
  readonly windowStartMs: number;
  readonly payload: ClientErrorPayload;
  suppressed: number;
  cancel: (() => void) | null;
}

export interface ClientErrorReporter {
  readonly report: (error: unknown, source: ClientErrorSource) => void;
  readonly dispose: () => void;
}

export function createClientErrorReporter(deps: ReporterDeps): ClientErrorReporter {
  const { clock, scheduler, appVersion, enqueue } = deps;
  const seenErrors = new Map<string, Seen>();

  function emit(payload: ClientErrorPayload, suppressedRepeats: number): void {
    const body =
      suppressedRepeats > 0 ? { ...payload, suppressed_repeats: suppressedRepeats } : payload;
    enqueue(buildClientError(body));
  }

  function forget(key: string, seen: Seen): void {
    seen.cancel?.();
    seenErrors.delete(key);
  }

  function flushRepeats(key: string, seen: Seen): void {
    forget(key, seen);
    if (seen.suppressed > 0) emit(seen.payload, seen.suppressed);
  }

  function flushExpired(nowMs: number): void {
    for (const [key, seen] of seenErrors) {
      if (!isInsideWindow(seen.windowStartMs, nowMs)) flushRepeats(key, seen);
    }
  }

  function makeRoom(): void {
    if (seenErrors.size < MAX_TRACKED_ERRORS) return;
    const quietFirst = [...seenErrors].sort(
      ([, a], [, b]) => Number(a.suppressed !== 0) - Number(b.suppressed !== 0),
    );
    const oldest = quietFirst[0];
    if (oldest !== undefined) flushRepeats(oldest[0], oldest[1]);
  }

  function countRepeat(key: string, seen: Seen, nowMs: number): void {
    seen.suppressed += 1;
    if (seen.cancel !== null) return;
    const remaining = seen.windowStartMs + DEDUPE_WINDOW_MS - nowMs;
    seen.cancel = scheduler.after(remaining, () => {
      flushRepeats(key, seen);
    });
  }

  function open(
    key: string,
    previous: Seen | undefined,
    payload: ClientErrorPayload,
    nowMs: number,
  ): void {
    const carried = previous?.suppressed ?? 0;
    if (previous !== undefined) forget(key, previous);
    flushExpired(nowMs);
    if (previous === undefined) makeRoom();
    seenErrors.set(key, { windowStartMs: nowMs, payload, suppressed: 0, cancel: null });
    emit(payload, carried);
  }

  function report(error: unknown, source: ClientErrorSource): void {
    if (!isReported(source, kindOfError(error))) return;
    const facts = factsOf(error);
    const payload = clientErrorPayload(source, facts, appVersion);
    const key = dedupeKey(source, facts);
    const nowMs = clock.now();
    const previous = seenErrors.get(key);
    if (previous !== undefined && isInsideWindow(previous.windowStartMs, nowMs)) {
      countRepeat(key, previous, nowMs);
      return;
    }
    open(key, previous, payload, nowMs);
  }

  function dispose(): void {
    for (const seen of seenErrors.values()) seen.cancel?.();
    seenErrors.clear();
  }

  return { report, dispose };
}
