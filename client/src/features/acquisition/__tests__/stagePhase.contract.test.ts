import { stageToPhase } from '@features/acquisition/core/stagePhase';

const PUBLISHED = ['search', 'select', 'download', 'tag', 'store', 'update_track'];

describe('the acquisition stages go-api publishes', () => {
  it.each(PUBLISHED)('%s maps to a phase of its own, not the unknown-stage fallback', (stage) => {
    expect(stageToPhase(stage)).not.toBe(stageToPhase('not-a-published-stage'));
  });

  it('an inherited object key is not a stage', () => {
    expect(stageToPhase('constructor')).toBe('working');
  });
});
