import type { Phase } from '@features/download/core/phase';
import { isFailed, isRunning, isSettled, phaseOfStage } from '@features/download/core/phase';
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
