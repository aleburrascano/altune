import { describe, expect, it } from 'vitest';
import { fieldsOf, listOf, numberOf, textOf, textOrNull } from '@shared/apiClient';
import type { Fields } from '@shared/apiClient';
import { IDLE_LISTEN, nextListenStep } from '@features/playback/core/listenSignals';
import type { ListenSignal, ListenSnapshot } from '@features/playback/core/listenSignals';
import type { PlayerPhase } from '@features/playback/ports/player';
import { libraryQueueTrack } from '@features/playback/core/track';
import { loadCases, namedRows } from '@testing/testCases';

const CASES = loadCases('telemetry', 'listen-signals.json');
const PHASES: readonly PlayerPhase[] = ['idle', 'loading', 'playing', 'paused', 'ended', 'failed'];

function phaseOf(text: string): PlayerPhase {
  const found = PHASES.find((phase) => phase === text);
  if (found === undefined) throw new Error(`unknown phase ${text}`);
  return found;
}

function snapshotOf(step: Fields): ListenSnapshot {
  const key = textOrNull(step['track'], 'track');
  return {
    track:
      key === null
        ? null
        : libraryQueueTrack({
            trackId: key,
            title: key,
            artist: null,
            artworkUrl: null,
            durationSeconds: null,
          }),
    phase: phaseOf(textOf(step['phase'], 'phase')),
    positionMs: numberOf(step['positionMs'], 'positionMs'),
    durationMs: numberOf(step['durationMs'], 'durationMs'),
  };
}

interface SignalAt {
  readonly at: number;
  readonly signal: ListenSignal;
}

function signalsOf(steps: readonly Fields[]): SignalAt[] {
  const found: SignalAt[] = [];
  let state = IDLE_LISTEN;
  steps.forEach((step, at) => {
    const next = nextListenStep(state, snapshotOf(step));
    state = next.state;
    for (const signal of next.signals) found.push({ at, signal });
  });
  return found;
}

function playingAt(positionMs: number, durationMs: number): Fields {
  return { track: 'a', phase: 'playing', positionMs, durationMs };
}

describe('the listen threshold: the cases shared with the Swift app', () => {
  it.each(namedRows(CASES, 'threshold'))('%s', (_name, row) => {
    const durationMs = numberOf(row['durationMs'], 'durationMs');
    const thresholdMs = numberOf(row['expectMs'], 'expectMs');
    const before = signalsOf([playingAt(0, durationMs), playingAt(thresholdMs - 1, durationMs)]);
    const reached = signalsOf([playingAt(0, durationMs), playingAt(thresholdMs, durationMs)]);

    expect(before).toEqual([]);
    expect(reached.map((found) => found.signal.type)).toEqual(['play']);
  });
});

describe('play, skip and completed from the player: the cases shared with the Swift app', () => {
  it.each(namedRows(CASES, 'sequences'))('%s', (_name, row) => {
    const steps = listOf(row['steps'], 'steps', fieldsOf);

    const seen = signalsOf(steps).map(({ at, signal }) => ({
      at,
      type: signal.type,
      track: signal.track.key,
      dwellMs: signal.dwellMs,
    }));

    expect(seen).toEqual(listOf(row['expect'], 'expect', fieldsOf));
  });
});
