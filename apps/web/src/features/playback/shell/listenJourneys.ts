import type { JourneyPort } from '@features/playback/ports/playbackPorts';
import type { Journey } from '@shared/telemetry';
import {
  beginPlayRequested,
  beginTrackEnded,
  continueAudioAudible,
  endTrackLeft,
} from '@shared/telemetry';

type Request = Journey<'play_requested'> | Journey<'track_ended'>;

export type Leaving = 'abandoned' | 'completed' | 'failed';

export interface AudibleFacts {
  readonly nextWasPrefetched: boolean;
}

export interface ListenJourneys {
  request(): void;
  trackEnded(): void;
  audible(facts: AudibleFacts): void;
  stalled(): void;
  resumed(): void;
  leave(how: Leaving): void;
  abandonRequest(): void;
  isListening(): boolean;
}

export interface ListenJourneyDeps {
  readonly journeys: JourneyPort;
  readonly now: () => number;
  readonly isOnline: () => boolean;
}

export function createListenJourneys(deps: ListenJourneyDeps): ListenJourneys {
  const { journeys, now } = deps;
  let requested: Request | null = null;
  let afterEnd: Journey<'track_ended'> | null = null;
  let listening: Journey<'audio_audible'> | null = null;
  let stalledAt: number | null = null;
  let stallMs = 0;

  function resumed(): void {
    if (stalledAt === null) return;
    stallMs += now() - stalledAt;
    stalledAt = null;
  }

  function leave(how: Leaving): void {
    const journey = listening;
    if (journey === null) return;
    listening = null;
    resumed();
    const stalled = Math.round(stallMs);
    const event = endTrackLeft(journey, {
      completed: how === 'completed',
      no_error: how !== 'failed',
      stall_ms: stalled,
      stall_cause: stalled > 0 ? 'network' : null,
    });
    if (event !== undefined) journeys.record(event);
  }

  return {
    request: () => {
      if (afterEnd !== null) {
        requested = afterEnd;
        afterEnd = null;
        return;
      }
      const started = beginPlayRequested(journeys.env, {
        online: deps.isOnline(),
        saved_offline: false,
      });
      journeys.record(started.event);
      requested = started.journey;
    },
    trackEnded: () => {
      leave('completed');
      const started = beginTrackEnded(journeys.env);
      journeys.record(started.event);
      afterEnd = started.journey;
    },
    audible: (facts) => {
      const from = requested;
      requested = null;
      if (from === null) return;
      const next = continueAudioAudible(from, journeys.env, {
        next_was_prefetched: facts.nextWasPrefetched,
        saved_offline: false,
        online: deps.isOnline(),
      });
      if (next === undefined) return;
      journeys.record(next.event);
      listening = next.journey;
      stallMs = 0;
      stalledAt = null;
    },
    stalled: () => {
      if (listening !== null && stalledAt === null) stalledAt = now();
    },
    resumed,
    leave,
    abandonRequest: () => {
      requested = null;
      afterEnd = null;
    },
    isListening: () => listening !== null,
  };
}
