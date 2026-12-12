import type { ClientEventType, Journey } from '@generated/events.generated';

const MAX_HELD = 64;

export interface JourneyBook {
  hold(journey: Journey<ClientEventType>, subject?: string): void;
  take<S extends ClientEventType>(start: S, subject?: string): Journey<S> | undefined;
  clear(): void;
}

function isJourneyOf<S extends ClientEventType>(
  journey: Journey<ClientEventType>,
  start: S,
): journey is Journey<S> {
  return journey.start === start;
}

function keyOf(start: ClientEventType, subject: string | undefined): string {
  return `${start}:${subject ?? ''}`;
}

export function createJourneyBook(): JourneyBook {
  const held = new Map<string, Journey<ClientEventType>>();
  return {
    hold: (journey, subject) => {
      const key = keyOf(journey.start, subject);
      held.delete(key);
      held.set(key, journey);
      for (const oldest of held.keys()) {
        if (held.size <= MAX_HELD) break;
        held.delete(oldest);
      }
    },
    take: (start, subject) => {
      const key = keyOf(start, subject);
      const journey = held.get(key);
      held.delete(key);
      return journey !== undefined && isJourneyOf(journey, start) ? journey : undefined;
    },
    clear: () => {
      held.clear();
    },
  };
}
