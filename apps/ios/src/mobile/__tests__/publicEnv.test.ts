import { publicEnv } from '@/mobile/wiring/publicEnv';

describe('publicEnv', () => {
  it('returns a string value as it is', () => {
    expect(publicEnv('https://api.example.test')).toBe('https://api.example.test');
  });

  it('keeps an empty string, which is a value somebody set', () => {
    expect(publicEnv('')).toBe('');
  });

  it.each<[string, unknown]>([
    ['undefined', undefined],
    ['null', null],
    ['a number', Number.MAX_SAFE_INTEGER],
    ['an object', {}],
  ])('turns %s into undefined', (_label, value) => {
    expect(publicEnv(value)).toBeUndefined();
  });
});
