import { clamp } from '@shared/math';

const UPPER_BOUND = 10;
const INSIDE_VALUE = 3;
const BELOW_VALUE = -2;
const ABOVE_VALUE = 42;
const EMPTY_LIST_VALUE = 5;

describe('clamp — holding a value inside its bounds', () => {
  it('returns the value when it is already inside the bounds', () => {
    expect(clamp(INSIDE_VALUE, 0, UPPER_BOUND)).toBe(INSIDE_VALUE);
  });

  it('returns the lower bound when the value is below it', () => {
    expect(clamp(BELOW_VALUE, 0, UPPER_BOUND)).toBe(0);
  });

  it('returns the upper bound when the value is above it', () => {
    expect(clamp(ABOVE_VALUE, 0, UPPER_BOUND)).toBe(UPPER_BOUND);
  });

  it('keeps both bounds themselves', () => {
    expect(clamp(0, 0, UPPER_BOUND)).toBe(0);
    expect(clamp(UPPER_BOUND, 0, UPPER_BOUND)).toBe(UPPER_BOUND);
  });

  it('returns the lower bound when the upper one is below it (an empty list index)', () => {
    expect(clamp(EMPTY_LIST_VALUE, 0, -1)).toBe(0);
  });
});
