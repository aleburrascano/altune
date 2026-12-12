import type { ClientEvent, Telemetry } from '@shared/telemetry';
import type { WireEvent } from '@shared/telemetry/core/events';
import { createJourneyBook } from '@shared/telemetry/core/journeyBook';

export const SCREEN_VIEW_EVENT: WireEvent = {
  type: 'screen_view',
  event_id: 'e-1',
  client_occurred_at: '2026-12-10T08:00:00.000Z',
  payload: { route: '/search', session_id: 's-1' },
};

export const RESULTS_SHOWN_EVENT: WireEvent = {
  type: 'results_shown',
  event_id: 'e-2',
  client_occurred_at: '2026-12-10T08:00:01.000Z',
  search_id: 'search-1',
  payload: { results: [{ position: 0, provider: null }] },
};

export interface RecordingTelemetry {
  readonly telemetry: Telemetry;
  readonly events: ClientEvent[];
  readonly screenViews: string[];
  readonly errors: { readonly error: unknown; readonly source: string }[];
}

export function typesOf(events: readonly ClientEvent[]): string[] {
  return events.map((event) => event.type);
}

export function recordingTelemetry(nowMs: () => number = () => 0): RecordingTelemetry {
  const events: ClientEvent[] = [];
  const screenViews: string[] = [];
  const errors: { readonly error: unknown; readonly source: string }[] = [];
  const journeys = createJourneyBook();
  return {
    events,
    screenViews,
    errors,
    telemetry: {
      journeyEnv: {
        nowMs,
        newCorrelationId: () => `journey-${String(events.length + 1)}`,
      },
      journeys,
      record: (event) => events.push(event),
      recordScreenView: (route) => screenViews.push(route),
      reportClientError: (error, source) => errors.push({ error, source }),
      setOwner: () => undefined,
      signOut: () => undefined,
      flush: () => Promise.resolve(),
      dispose: () => undefined,
    },
  };
}

export function eventTypes(recorded: RecordingTelemetry): string[] {
  return recorded.events.map((event) => event.type);
}

export function performedActions(recorded: RecordingTelemetry): unknown[] {
  return recorded.events
    .filter((event) => event.type === 'action_performed')
    .map((event) => event.payload);
}

interface Watcher {
  readonly callback: IntersectionObserverCallback;
  readonly elements: Set<Element>;
  readonly observer: IntersectionObserver;
}

export interface FakeIntersection {
  observed(): Element[];
  reveal(ratio: number): void;
  restore(): void;
}

export function installFakeIntersection(): FakeIntersection {
  const original = globalThis.IntersectionObserver;
  const watchers = new Set<Watcher>();

  class FakeObserver implements IntersectionObserver {
    readonly root = null;
    readonly rootMargin = '0px';
    readonly thresholds: readonly number[] = [];
    private readonly watcher: Watcher;

    constructor(callback: IntersectionObserverCallback) {
      this.watcher = { callback, elements: new Set(), observer: this };
      watchers.add(this.watcher);
    }

    observe(element: Element): void {
      this.watcher.elements.add(element);
    }

    unobserve(element: Element): void {
      this.watcher.elements.delete(element);
    }

    disconnect(): void {
      watchers.delete(this.watcher);
    }

    takeRecords(): IntersectionObserverEntry[] {
      return [];
    }
  }

  globalThis.IntersectionObserver = FakeObserver;

  return {
    observed: () => [...watchers].flatMap((watcher) => [...watcher.elements]),
    reveal: (ratio) => {
      for (const watcher of [...watchers]) {
        const entries = [...watcher.elements].map(
          (target): IntersectionObserverEntry => ({
            target,
            intersectionRatio: ratio,
            isIntersecting: ratio > 0,
            time: 0,
            boundingClientRect: target.getBoundingClientRect(),
            intersectionRect: target.getBoundingClientRect(),
            rootBounds: null,
          }),
        );
        watcher.callback(entries, watcher.observer);
      }
    },
    restore: () => {
      globalThis.IntersectionObserver = original;
    },
  };
}
