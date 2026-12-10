import { describe, expect, it } from 'vitest';
import { toVolume, volumeLabel } from '@features/playback/core/volume';

const BELOW = -3;
const ABOVE = 4;
const HALF = 0.5;
const ALMOST_THREE_QUARTERS = 0.255;

describe('volume', () => {
  it('keeps a volume between silent and full, and reads a bad value as silent', () => {
    expect([toVolume(BELOW), toVolume(HALF), toVolume(ABOVE), toVolume(Number.NaN)]).toEqual([
      0,
      HALF,
      1,
      0,
    ]);
  });

  it('says the volume as a percentage', () => {
    expect(volumeLabel(ALMOST_THREE_QUARTERS)).toBe('26%');
  });
});
