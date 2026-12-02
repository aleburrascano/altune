import { systemRandom, type Random } from '@shared/id';

const SAMPLES = 200;

describe('systemRandom', () => {
  it('is usable as a Random', () => {
    const random: Random = systemRandom;
    expect(typeof random()).toBe('number');
  });

  it('returns values in [0, 1)', () => {
    for (let i = 0; i < SAMPLES; i++) {
      const value = systemRandom();
      expect(value).toBeGreaterThanOrEqual(0);
      expect(value).toBeLessThan(1);
    }
  });

  it('does not return the same value every call', () => {
    const values = new Set(Array.from({ length: SAMPLES }, () => systemRandom()));
    expect(values.size).toBeGreaterThan(1);
  });
});
