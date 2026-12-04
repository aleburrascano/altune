import { subscribeAppState } from '@shared/lifecycle';
import type { OperationalEventType } from '@shared/telemetry/core/operationalEvent';
import type { Telemetry } from '@shared/telemetry/shell/telemetry';

export const HEALTH_BATCH = 25;

interface HealthTallyOptions<K extends string> {
  telemetry: Pick<Telemetry, 'recordEvent'>;
  eventType: OperationalEventType;
  keys: readonly K[];
  onFlushFailure: (error: unknown) => void;
}

interface HealthTally<K extends string> {
  count: (key: K) => void;
  flush: () => void;
  reset: () => void;
}

interface TallyState {
  tally: Record<string, number>;
  outcomes: number;
  listening: boolean;
}

function emptyTally(keys: readonly string[]): Record<string, number> {
  return Object.fromEntries(keys.map((key) => [key, 0]));
}

function resetState(state: TallyState, keys: readonly string[]): void {
  state.tally = emptyTally(keys);
  state.outcomes = 0;
}

function flushState<K extends string>(
  state: TallyState,
  { telemetry, eventType, keys, onFlushFailure }: HealthTallyOptions<K>,
): void {
  if (state.outcomes === 0) return;
  const payload = state.tally;
  resetState(state, keys);
  telemetry.recordEvent({ type: eventType, payload }).catch(onFlushFailure);
}

function flushOnBackground<K extends string>(
  state: TallyState,
  options: HealthTallyOptions<K>,
): void {
  if (state.listening) return;
  state.listening = true;
  subscribeAppState((status) => {
    if (status === 'background') flushState(state, options);
  });
}

function countOutcome<K extends string>(
  state: TallyState,
  options: HealthTallyOptions<K>,
  key: K,
): void {
  flushOnBackground(state, options);
  state.tally[key] = (state.tally[key] ?? 0) + 1;
  state.outcomes += 1;
  if (state.outcomes >= HEALTH_BATCH) flushState(state, options);
}

function newState(keys: readonly string[]): TallyState {
  return { tally: emptyTally(keys), outcomes: 0, listening: false };
}

export function createHealthTally<K extends string>(
  options: HealthTallyOptions<K>,
): HealthTally<K> {
  const state = newState(options.keys);
  return {
    count: (key) => countOutcome(state, options, key),
    flush: () => flushState(state, options),
    reset: () => resetState(state, options.keys),
  };
}
