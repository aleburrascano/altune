import { screenViewEvent, withSession } from '@shared/telemetry/core/events';
import type { ClientEvent } from '@shared/telemetry/core/events';
import { makeSessionId, sessionRotates } from '@shared/telemetry/core/session';
import type { Telemetry, TelemetryDeps } from '@shared/telemetry/ports/telemetry';
import { createClientErrorReporter } from '@shared/telemetry/shell/clientErrors';
import { createOutbox } from '@shared/telemetry/shell/outbox';

export function createTelemetry(deps: TelemetryDeps): Telemetry {
  const { clock, lifecycle } = deps;
  let sessionId = makeSessionId(clock.now(), clock.random());
  let lastActivityMs = clock.now();

  function currentSessionId(): string {
    const nowMs = clock.now();
    if (sessionRotates(lastActivityMs, nowMs)) sessionId = makeSessionId(nowMs, clock.random());
    lastActivityMs = nowMs;
    return sessionId;
  }

  const outbox = createOutbox(deps);

  function record(event: ClientEvent): void {
    outbox.enqueue(withSession(event, currentSessionId()));
  }

  const errors = createClientErrorReporter({
    clock,
    scheduler: deps.scheduler,
    appVersion: deps.appVersion,
    enqueue: record,
  });

  const unsubscribes = [
    lifecycle.onHidden(() => {
      void outbox.flush();
    }),
    lifecycle.onVisible(() => {
      void outbox.flush();
    }),
  ];

  return {
    record,
    recordScreenView: (route) => {
      record(screenViewEvent(route));
    },
    reportClientError: errors.report,
    setOwner: outbox.setOwner,
    signOut: () => {
      outbox.clear();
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
