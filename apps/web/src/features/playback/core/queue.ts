import { shuffledKeys } from '@features/playback/core/random';

export type RepeatMode = 'off' | 'all' | 'one';

export interface QueueState {
  readonly order: readonly string[];
  readonly natural: readonly string[];
  readonly current: number;
  readonly repeat: RepeatMode;
  readonly shuffled: boolean;
}

export interface QueueStep {
  readonly state: QueueState;
  readonly play: string | null;
}

export const EMPTY_QUEUE: QueueState = {
  order: [],
  natural: [],
  current: -1,
  repeat: 'off',
  shuffled: false,
};

const REPEAT_CYCLE: Readonly<Record<RepeatMode, RepeatMode>> = {
  off: 'all',
  all: 'one',
  one: 'off',
};

export function nextRepeat(mode: RepeatMode): RepeatMode {
  return REPEAT_CYCLE[mode];
}

export function keyAt(state: QueueState, index: number): string | null {
  return state.order[index] ?? null;
}

export function currentKey(state: QueueState): string | null {
  return keyAt(state, state.current);
}

function isPosition(length: number, index: number): boolean {
  return Number.isInteger(index) && index >= 0 && index < length;
}

export function rankAt(keys: readonly string[], index: number): number {
  const key = keys[index];
  return keys.slice(0, index).filter((other) => other === key).length;
}

export function occurrenceIndex(keys: readonly string[], key: string, rank: number): number {
  const positions = keys.map((other, at) => (other === key ? at : -1)).filter((at) => at >= 0);
  return positions[Math.min(rank, positions.length - 1)] ?? -1;
}

function naturalPositionOfCurrent(state: QueueState): number {
  const key = currentKey(state);
  if (key === null) return -1;
  return occurrenceIndex(state.natural, key, rankAt(state.order, state.current));
}

function stay(state: QueueState): QueueStep {
  return { state, play: null };
}

function moveTo(state: QueueState, index: number): QueueStep {
  return { state: { ...state, current: index }, play: keyAt(state, index) };
}

function inserted(keys: readonly string[], at: number, key: string): string[] {
  return [...keys.slice(0, at), key, ...keys.slice(at)];
}

export function loadQueue(state: QueueState, keys: readonly string[], start: number): QueueState {
  const last = keys.length - 1;
  const first = Number.isInteger(start) ? start : 0;
  return {
    ...state,
    order: keys,
    natural: keys,
    current: Math.min(Math.max(first, 0), last),
    shuffled: false,
  };
}

export function shuffleQueue(state: QueueState, seed: number): QueueState {
  const key = currentKey(state);
  if (key === null) return { ...state, shuffled: true };
  const rest = state.order.filter((_, at) => at !== state.current);
  return { ...state, order: [key, ...shuffledKeys(rest, seed)], current: 0, shuffled: true };
}

export function unshuffleQueue(state: QueueState): QueueState {
  const position = naturalPositionOfCurrent(state);
  const current = state.natural.length === 0 ? -1 : Math.max(position, 0);
  return { ...state, order: state.natural, current, shuffled: false };
}

export function skipNext(state: QueueState): QueueStep {
  const next = state.current + 1;
  if (state.order.length === 0) return stay(state);
  if (next < state.order.length) return moveTo(state, next);
  return state.repeat === 'all' ? moveTo(state, 0) : stay(state);
}

export function advance(state: QueueState): QueueStep {
  if (state.repeat === 'one' && state.order.length > 0) return moveTo(state, state.current);
  return skipNext(state);
}

export function skipPrevious(state: QueueState): QueueStep {
  if (state.order.length === 0) return stay(state);
  if (state.current > 0) return moveTo(state, state.current - 1);
  return moveTo(state, state.repeat === 'all' ? state.order.length - 1 : 0);
}

export function jumpTo(state: QueueState, index: number): QueueStep {
  return isPosition(state.order.length, index) ? moveTo(state, index) : stay(state);
}

function currentAfterMove(current: number, from: number, to: number): number {
  if (from === current) return to;
  if (from < current && to >= current) return current - 1;
  if (from > current && to <= current) return current + 1;
  return current;
}

export function moveEntry(state: QueueState, from: number, to: number): QueueState {
  const { length } = state.order;
  const key = keyAt(state, from);
  if (from === to || key === null || !isPosition(length, to)) return state;
  const rest = state.order.filter((_, at) => at !== from);
  const order = inserted(rest, to, key);
  return {
    ...state,
    order,
    natural: state.shuffled ? state.natural : order,
    current: currentAfterMove(state.current, from, to),
  };
}

function currentAfterRemoval(state: QueueState, removed: number, remaining: number): number {
  if (remaining === 0) return -1;
  if (removed < state.current) return state.current - 1;
  return removed === state.current ? Math.min(state.current, remaining - 1) : state.current;
}

function withoutOccurrence(keys: readonly string[], key: string, rank: number): string[] {
  const dropped = occurrenceIndex(keys, key, rank);
  return keys.filter((_, at) => at !== dropped);
}

export function removeEntry(state: QueueState, index: number): QueueState {
  const key = keyAt(state, index);
  if (key === null) return state;
  const order = state.order.filter((_, at) => at !== index);
  const natural = state.shuffled
    ? withoutOccurrence(state.natural, key, rankAt(state.order, index))
    : order;
  return { ...state, order, natural, current: currentAfterRemoval(state, index, order.length) };
}

export function playNext(state: QueueState, key: string): QueueState {
  const order = inserted(state.order, state.current + 1, key);
  const naturalAt = state.current < 0 ? 0 : naturalPositionOfCurrent(state) + 1;
  return {
    ...state,
    order,
    natural: state.shuffled ? inserted(state.natural, naturalAt, key) : order,
    current: Math.max(state.current, 0),
  };
}

export function enqueue(state: QueueState, key: string): QueueState {
  return {
    ...state,
    order: [...state.order, key],
    natural: [...state.natural, key],
    current: Math.max(state.current, 0),
  };
}
