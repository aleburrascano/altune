import {
  msToSeconds,
  progressSecondsToMs,
  progressSecondsToRoundedMs,
  secondsToMs,
} from '@features/playback/core/time';

const ROUNDS_UP_SECONDS = 1.2346;
const ROUNDED_UP_MS = 1235;
const ROUNDS_DOWN_SECONDS = 1.2344;
const ROUNDED_DOWN_MS = 1234;
const PRECISE_SECONDS = 1.2345;
const PRECISE_MS = 1234.5;
const PRECISE_MS_DIGITS = 6;
const WHOLE_SECONDS = 3;
const WHOLE_SECONDS_MS = 3000;

describe('progressSecondsToMs — native TrackPlayer seconds to milliseconds', () => {
  it('keeps sub-millisecond precision', () => {
    expect(progressSecondsToMs(PRECISE_SECONDS)).toBeCloseTo(PRECISE_MS, PRECISE_MS_DIGITS);
  });

  it('converts whole seconds exactly', () => {
    expect(progressSecondsToMs(WHOLE_SECONDS)).toBe(WHOLE_SECONDS_MS);
  });
});

describe('progressSecondsToRoundedMs — native TrackPlayer seconds to whole milliseconds', () => {
  it('rounds to the nearest millisecond', () => {
    expect(progressSecondsToRoundedMs(ROUNDS_UP_SECONDS)).toBe(ROUNDED_UP_MS);
    expect(progressSecondsToRoundedMs(ROUNDS_DOWN_SECONDS)).toBe(ROUNDED_DOWN_MS);
  });

  it('returns zero for zero', () => {
    expect(progressSecondsToRoundedMs(0)).toBe(0);
  });
});

const WHOLE_MS = 1234;
const WHOLE_MS_IN_SECONDS = 1.234;

describe('secondsToMs — media element seconds to whole milliseconds', () => {
  it('rounds to the nearest millisecond', () => {
    expect(secondsToMs(ROUNDS_UP_SECONDS)).toBe(ROUNDED_UP_MS);
    expect(secondsToMs(ROUNDS_DOWN_SECONDS)).toBe(ROUNDED_DOWN_MS);
  });

  it('returns zero for a non-finite reading', () => {
    expect(secondsToMs(NaN)).toBe(0);
    expect(secondsToMs(Infinity)).toBe(0);
  });
});

describe('msToSeconds — milliseconds to seconds', () => {
  it('divides without rounding', () => {
    expect(msToSeconds(WHOLE_MS)).toBe(WHOLE_MS_IN_SECONDS);
    expect(msToSeconds(0)).toBe(0);
  });

  it('passes a non-finite value through unguarded', () => {
    expect(msToSeconds(Infinity)).toBe(Infinity);
  });
});
