import fc from 'fast-check';

import { countLabel, formatDuration } from '@shared/ui';

const SECONDS_PER_MINUTE = 60;
const SECONDS_PER_TEN_MINUTES = 600;
const SECONDS_PER_HOUR = 3600;
const FRACTIONAL_SECONDS = 65.7;
const FOUR_MINUTES_THIRTY_TWO_SECONDS = 272;
const PLURAL_COUNT = 2;
const MANY_COUNT = 11;
const SMALL_PLURAL_COUNT = 3;
const A_FEW_SECONDS_BELOW_ZERO = -5;
const DURATION_PATTERN = /^\d+:[0-5]\d$/;

describe('formatDuration — boundaries the minutes/seconds arithmetic turns on', () => {
  it.each<[number, string]>([
    [0, '0:00'],
    [SECONDS_PER_MINUTE - 1, '0:59'],
    [SECONDS_PER_MINUTE, '1:00'],
    [SECONDS_PER_MINUTE + 1, '1:01'],
    [SECONDS_PER_TEN_MINUTES - 1, '9:59'],
    [SECONDS_PER_TEN_MINUTES, '10:00'],
    [SECONDS_PER_HOUR - 1, '59:59'],
    [SECONDS_PER_HOUR, '60:00'],
  ])('formats %i seconds as %s', (totalSeconds, expected) => {
    expect(formatDuration(totalSeconds)).toBe(expected);
  });

  it('floors a non-integer number of seconds before splitting minutes/seconds', () => {
    expect(formatDuration(FRACTIONAL_SECONDS)).toBe('1:05');
  });
});

describe('formatDuration — a Track duration renders as the m:ss the app promises', () => {
  it('renders a four-minute-thirty-two-second Track as "4:32"', () => {
    expect(formatDuration(FOUR_MINUTES_THIRTY_TWO_SECONDS)).toBe('4:32');
  });
});

describe('law: formatDuration over any finite input, negative included', () => {
  it('always produces an m:ss string with zero-padded, sub-60 seconds', () => {
    fc.assert(
      fc.property(
        fc.double({ min: -1_000_000, max: 1_000_000, noNaN: true, noDefaultInfinity: true }),
        (totalSeconds) => {
          expect(formatDuration(totalSeconds)).toMatch(DURATION_PATTERN);
        },
      ),
    );
  });

  it('reconstructs the clamped floored input from its own minutes*60 + seconds', () => {
    fc.assert(
      fc.property(
        fc.double({ min: -1_000_000, max: 1_000_000, noNaN: true, noDefaultInfinity: true }),
        (totalSeconds) => {
          const parts = formatDuration(totalSeconds).split(':').map(Number);
          expect(parts[0]! * SECONDS_PER_MINUTE + parts[1]!).toBe(
            Math.max(0, Math.floor(totalSeconds)),
          );
        },
      ),
    );
  });
});

describe('countLabel — the count decides singular vs plural, one is the only singular', () => {
  it('returns the singular form only for a count of exactly one', () => {
    expect(countLabel(1, 'track')).toBe('track');
  });

  it.each<[number]>([[0], [PLURAL_COUNT], [MANY_COUNT]])('returns the plural form for %i', (n) => {
    expect(countLabel(n, 'track')).toBe('tracks');
  });

  it('defaults the plural to the singular with an appended "s"', () => {
    expect(countLabel(SMALL_PLURAL_COUNT, 'result')).toBe('results');
  });

  it('uses an explicit plural override when one is given', () => {
    expect(countLabel(PLURAL_COUNT, 'result', 'matches')).toBe('matches');
    expect(countLabel(1, 'result', 'matches')).toBe('result');
  });
});

describe('formatDuration — a negative duration clamps to zero rather than rendering "-1:-5"', () => {
  it.each<[number, string]>([
    [-1, '0:00'],
    [A_FEW_SECONDS_BELOW_ZERO, '0:00'],
    [-(SECONDS_PER_MINUTE - 1), '0:00'],
    [-SECONDS_PER_MINUTE, '0:00'],
    [-SECONDS_PER_HOUR, '0:00'],
  ])('renders %i seconds as %s', (totalSeconds, expected) => {
    expect(formatDuration(totalSeconds)).toBe(expected);
  });

  it('reaches the clamp through the two call sites that guard only against null', () => {
    const fromTrackExtras = -12;
    expect(formatDuration(fromTrackExtras)).toMatch(DURATION_PATTERN);
  });
});
