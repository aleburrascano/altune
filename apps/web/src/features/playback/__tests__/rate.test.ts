import { describe, expect, it } from 'vitest';
import { fieldsOf } from '@shared/apiClient';
import { PLAYBACK_RATES, isRate, rateLabel } from '@features/playback/core/rate';
import { load, numbers } from '@features/playback/__tests__/sharedCases';

const NOT_OFFERED = 3;
const FAST = 1.5;

describe('playback speeds', () => {
  it('offers the same speeds as every client', () => {
    const options = fieldsOf(load('sleep-timer.json')['options'], 'options');

    expect(PLAYBACK_RATES).toEqual(numbers(options['rates'], 'rates'));
  });

  it('knows an offered speed from one that is not', () => {
    expect([isRate(FAST), isRate(NOT_OFFERED), isRate(Number.NaN)]).toEqual([true, false, false]);
  });

  it('writes a speed with a times sign', () => {
    expect(rateLabel(FAST)).toBe('1.5×');
  });
});
