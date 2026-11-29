import fc from 'fast-check';

import { formatBytes } from '@features/settings/core/formatBytes';

describe('formatBytes', () => {
  it.each<[string, number, string]>([
    ['the < 1024 arm', 1023, '1023 B'],
    ['zero bytes', 0, '0 B'],
    ['exactly 1024, the first KB boundary', 1024, '1.0 KB'],
    ['exactly 1024^2 - 1, one byte short of a full MB', 1024 * 1024 - 1, '1024 KB'],
    ['exactly 1024^2, the first MB boundary', 1024 * 1024, '1.0 MB'],
    ['exactly 1024^3, the first GB boundary', 1024 * 1024 * 1024, '1.0 GB'],
    ['value < 10 still uses toFixed(1)', 9 * 1024, '9.0 KB'],
    ['value === 10 switches to Math.round', 10 * 1024, '10 KB'],
    [
      'a terabyte clamps at GB instead of walking off the units array',
      1024 * 1024 * 1024 * 1024,
      '1024 GB',
    ],
  ])('%s: formatBytes(%i) === %s', (_label, bytes, expected) => {
    expect(formatBytes(bytes)).toBe(expected);
  });
});

describe('law: formatBytes always ends in one of the four known units', () => {
  it('holds for any non-negative integer', () => {
    fc.assert(
      fc.property(fc.integer({ min: 0, max: Number.MAX_SAFE_INTEGER }), (bytes) => {
        const formatted = formatBytes(bytes);

        expect(/ (B|KB|MB|GB)$/.test(formatted)).toBe(true);
      }),
    );
  });
});
