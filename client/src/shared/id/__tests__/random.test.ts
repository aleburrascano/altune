import { randomBase36, systemRandom, type Random } from '@shared/id';

const SAMPLES = 200;
const LOWEST = 0;
const HIGHEST = 0.999999;
const MIDDLE = 0.5;
const BASE = 36;
const LENGTH = 8;

describe('randomBase36', () => {
  it('is that many base-36 characters whatever the random source returns', () => {
    expect(randomBase36(() => LOWEST, LENGTH)).toBe('00000000');
    expect(randomBase36(() => HIGHEST, LENGTH)).toBe('zzzzzzzz');
  });

  it('follows the random source one character at a time', () => {
    const draws = Array.from('037aeilp', (digit) => (parseInt(digit, BASE) + MIDDLE) / BASE);
    let next = 0;
    const text = randomBase36(() => draws[next++] ?? LOWEST, LENGTH);
    expect(text).toBe('037aeilp');
    expect(next).toBe(draws.length);
  });
});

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
