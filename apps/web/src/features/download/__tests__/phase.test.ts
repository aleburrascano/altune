import type { Phase } from '@features/download/core/phase';
import {
  IN_FLIGHT_PHASES,
  isFailed,
  isRunning,
  isSettled,
  phaseOfStage,
  stepFill,
} from '@features/download/core/phase';
import { describe, expect, it } from 'vitest';

describe('the step a download is at', () => {
  it.each<[Phase, 'running' | 'finished' | 'failed']>([
    ['finding', 'running'],
    ['downloading', 'running'],
    ['finishing', 'running'],
    ['done', 'finished'],
    ['failed', 'failed'],
    ['retrying', 'failed'],
  ])('%s counts as %s', (phase, kind) => {
    expect(isRunning(phase)).toBe(kind === 'running');
    expect(isSettled(phase)).toBe(kind !== 'running');
    expect(isFailed(phase)).toBe(kind === 'failed');
  });

  it.each([undefined, null, 'toString'])(
    'is not known from %s in the place of a stage',
    (stage) => {
      expect(phaseOfStage(stage)).toBeNull();
    },
  );
});

describe('how full each of the three steps is drawn, in percent', () => {
  it.each<[Phase, string]>([
    ['finding', '40 0 0'],
    ['downloading', '100 50 0'],
    ['finishing', '100 100 50'],
    ['done', '100 100 100'],
    ['failed', '100 100 100'],
    ['retrying', '100 100 100'],
  ])('%s is drawn as %s', (phase, fills) => {
    const drawn = IN_FLIGHT_PHASES.map((step) => stepFill(step, phase));

    expect(drawn.join(' ')).toBe(fills);
  });
});
