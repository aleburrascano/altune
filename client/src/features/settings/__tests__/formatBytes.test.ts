import fc from 'fast-check';

import { formatBytes } from '@features/settings/core/formatBytes';

const KIB = 1024;
const MIB = 1_048_576;
const GIB = 1_073_741_824;
const TIB = 1_099_511_627_776;
const NINE_KIB = 9_216;
const TEN_KIB = 10_240;
const KNOWN_UNIT_SUFFIX = / (B|KB|MB|GB)$/;

describe('formatBytes', () => {
  it.each<[string, number, string]>([
    ['the < 1024 arm', KIB - 1, '1023 B'],
    ['zero bytes', 0, '0 B'],
    ['exactly 1024, the first KB boundary', KIB, '1.0 KB'],
    ['exactly 1024^2 - 1, one byte short of a full MB', MIB - 1, '1024 KB'],
    ['exactly 1024^2, the first MB boundary', MIB, '1.0 MB'],
    ['exactly 1024^3, the first GB boundary', GIB, '1.0 GB'],
    ['value < 10 still uses toFixed(1)', NINE_KIB, '9.0 KB'],
    ['value === 10 switches to Math.round', TEN_KIB, '10 KB'],
    ['a terabyte clamps at GB instead of walking off the units array', TIB, '1024 GB'],
  ])('%s: formatBytes(%i) === %s', (_label, bytes, expected) => {
    expect(formatBytes(bytes)).toBe(expected);
  });
});

describe('law: formatBytes always ends in one of the four known units', () => {
  it('holds for any non-negative integer', () => {
    fc.assert(
      fc.property(fc.integer({ min: 0, max: Number.MAX_SAFE_INTEGER }), (bytes) => {
        const formatted = formatBytes(bytes);

        expect(KNOWN_UNIT_SUFFIX.test(formatted)).toBe(true);
      }),
    );
  });
});
