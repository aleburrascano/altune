import type { BuiltEvent } from '@shared/telemetry/core/events';
import { isOpenEvent, screenViewEvent, withSession } from '@shared/telemetry/core/events';
import { makeSessionId, sessionRotates } from '@shared/telemetry/core/session';
import type { Telemetry, TelemetryDeps } from '@shared/telemetry/ports/telemetry';
import { createClientErrorReporter } from '@shared/telemetry/shell/clientErrors';
import { createOutbox } from '@shared/telemetry/shell/outbox';

export function createTelemetry(deps: TelemetryDeps): Telemetry {
  const { clock, lifecycle } = deps;
  let sessionId = makeSessionId(clock.now(), clock.random());
  let lastActivityMs = clock.now();
  let signedIn = false;

  function currentSessionId(): string {
    const nowMs = clock.now();
    if (sessionRotates(lastActivityMs, nowMs)) sessionId = makeSessionId(nowMs, clock.random());
    lastActivityMs = nowMs;
    return sessionId;
  }

  const outbox = createOutbox(deps);

  function record(event: BuiltEvent): void {
    if (isOpenEvent(event, signedIn)) outbox.enqueue(event, true);
    else outbox.enqueue(withSession(event, currentSessionId()), false);
  }

  const errors = createClientErrorReporter({
    clock,
    scheduler: deps.scheduler,
    appVersion: deps.appVersion,
    enqueue: record,
  });

  const unsubscribes = [
    lifecycle.onHidden(() => {
      outbox.persist();
      void outbox.flush();
    }),
    lifecycle.onVisible(() => {
      void outbox.flush();
    }),
  ];

  return {
    journeyEnv: {
      nowMs: () => clock.monotonicNow(),
      newCorrelationId: () => clock.newId(),
    },
    record,
    recordScreenView: (screen) => {
      record(screenViewEvent(screen));
    },
    reportClientError: errors.report,
    setOwner: (userId) => {
      signedIn = userId !== null;
      outbox.setOwner(userId);
    },
    signOut: () => {
      outbox.clear();
      signedIn = false;
      sessionId = makeSessionId(clock.now(), clock.random());
      lastActivityMs = clock.now();
    },
    flush: outbox.flush,
    dispose: () => {
      unsubscribes.forEach((unsubscribe) => {
        unsubscribe();
      });
      errors.dispose();
      outbox.dispose();
    },
  };
}
