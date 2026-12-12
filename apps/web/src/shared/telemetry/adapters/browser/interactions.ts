export interface InteractionFacts {
  readonly interactionMs: number;
  readonly inputDelayMs: number;
  readonly processingMs: number;
  readonly presentationDelayMs: number;
}

export interface InteractionWatch {
  readonly worst: () => InteractionFacts | undefined;
  readonly stop: () => void;
}

interface ObserveInit {
  readonly type: string;
  readonly buffered: boolean;
  readonly durationThreshold: number;
}

interface EntryObserver {
  observe(init: ObserveInit): void;
  disconnect(): void;
}

export interface InteractionHost {
  readonly supports: (type: string) => boolean;
  readonly observer: (listener: (entries: readonly PerformanceEntry[]) => void) => EntryObserver;
}

const SHORTEST_COUNTED_MS = 16;

function factsOf(entry: PerformanceEntry): InteractionFacts | undefined {
  if (!('processingStart' in entry) || !('processingEnd' in entry)) return undefined;
  const { processingStart, processingEnd } = entry;
  if (typeof processingStart !== 'number' || typeof processingEnd !== 'number') return undefined;
  const processingMs = Math.max(0, processingEnd - processingStart);
  const inputDelayMs = Math.max(0, processingStart - entry.startTime);
  return {
    interactionMs: Math.round(entry.duration),
    inputDelayMs: Math.round(inputDelayMs),
    processingMs: Math.round(processingMs),
    presentationDelayMs: Math.round(Math.max(0, entry.duration - inputDelayMs - processingMs)),
  };
}

const NOTHING_SEEN: InteractionWatch = { worst: () => undefined, stop: () => undefined };

export function watchInteractions(host: InteractionHost): InteractionWatch {
  if (!host.supports('event')) return NOTHING_SEEN;
  let worst: InteractionFacts | undefined;
  const observer = host.observer((entries) => {
    for (const entry of entries) {
      const facts = factsOf(entry);
      if (facts !== undefined && facts.interactionMs > (worst?.interactionMs ?? -1)) worst = facts;
    }
  });
  observer.observe({ type: 'event', buffered: true, durationThreshold: SHORTEST_COUNTED_MS });
  return { worst: () => worst, stop: () => observer.disconnect() };
}

export function browserInteractionHost(): InteractionHost {
  return {
    supports: (type) =>
      typeof PerformanceObserver !== 'undefined' &&
      PerformanceObserver.supportedEntryTypes.includes(type),
    observer: (listener) => {
      const observer = new PerformanceObserver((list) => {
        listener(list.getEntries());
      });
      return {
        observe: (init) => {
          observer.observe(init);
        },
        disconnect: () => {
          observer.disconnect();
        },
      };
    },
  };
}
