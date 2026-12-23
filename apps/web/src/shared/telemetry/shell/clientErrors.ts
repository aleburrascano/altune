import { buildClientError } from '@generated/events.generated';
import type { Scheduler } from '@shared/lifetime';
import { startLifetime } from '@shared/lifetime';
import type { ClientErrorSource } from '@shared/telemetry/core/clientErrors';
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
import type { BuiltEvent, ClientErrorFields } from '@shared/telemetry/core/events';
import type { TelemetryClock } from '@shared/telemetry/ports/telemetry';

interface ReporterDeps {
  readonly clock: TelemetryClock;
  readonly scheduler?: Scheduler | undefined;
  readonly appVersion: string;
  readonly enqueue: (event: BuiltEvent) => void;
}

interface Seen {
  readonly windowStartMs: number;
  readonly payload: ClientErrorFields;
  suppressed: number;
}

export interface ClientErrorReporter {
  readonly report: (error: unknown, source: ClientErrorSource) => void;
  readonly dispose: () => void;
}

export function createClientErrorReporter(deps: ReporterDeps): ClientErrorReporter {
  const { clock, appVersion, enqueue } = deps;
  const life = startLifetime<string>(deps.scheduler);
  const seenErrors = new Map<string, Seen>();

  function emit(payload: ClientErrorFields, suppressedRepeats: number): void {
    const body =
      suppressedRepeats > 0 ? { ...payload, suppressed_repeats: suppressedRepeats } : payload;
    enqueue(buildClientError(body));
  }

  function forget(key: string): void {
    life.stop(key);
    seenErrors.delete(key);
  }

  function flushRepeats(key: string, seen: Seen): void {
    forget(key);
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
    if (life.has(key)) return;
    const remaining = seen.windowStartMs + DEDUPE_WINDOW_MS - nowMs;
    life.after(key, remaining, () => {
      flushRepeats(key, seen);
    });
  }

  function open(
    key: string,
    previous: Seen | undefined,
    payload: ClientErrorFields,
    nowMs: number,
  ): void {
    const carried = previous?.suppressed ?? 0;
    if (previous !== undefined) forget(key);
    flushExpired(nowMs);
    if (previous === undefined) makeRoom();
    seenErrors.set(key, { windowStartMs: nowMs, payload, suppressed: 0 });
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
    life.end();
    seenErrors.clear();
  }

  return { report, dispose };
}
