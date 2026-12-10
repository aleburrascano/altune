import { clampedExponent, equalJitterMs } from '@shared/timing';

const BASE_MS = 1_000;
const CAP_MS = 30_000;
const SMALL_EXPONENT = 2;
const HUGE_EXPONENT = 30;
const NEGATIVE_ATTEMPT = -3;
const MID_ATTEMPT = 4;
const BEYOND_MAX_ATTEMPT = 99;
const HALF_OF_FOUR_SECONDS_MS = 2_000;
const FOUR_SECONDS_MS = 4_000;

describe('clampedExponent', () => {
  it.each([
    [NEGATIVE_ATTEMPT, 0, 0],
    [MID_ATTEMPT, 0, MID_ATTEMPT],
    [0, 1, 1],
    [BEYOND_MAX_ATTEMPT, 1, HUGE_EXPONENT],
  ])('attempt %d with floor %d gives %d', (attempt, floor, expected) => {
    expect(clampedExponent(attempt, floor)).toBe(expected);
  });
});

describe('equalJitterMs', () => {
  it('spans half the ceiling to the full ceiling', () => {
    expect(equalJitterMs(BASE_MS, CAP_MS, SMALL_EXPONENT, 0)).toBe(HALF_OF_FOUR_SECONDS_MS);
    expect(equalJitterMs(BASE_MS, CAP_MS, SMALL_EXPONENT, 1)).toBe(FOUR_SECONDS_MS);
  });

  it('never exceeds the cap', () => {
    expect(equalJitterMs(BASE_MS, CAP_MS, HUGE_EXPONENT, 1)).toBe(CAP_MS);
  });
});
