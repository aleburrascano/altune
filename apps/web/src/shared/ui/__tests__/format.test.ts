import { formatDuration } from '@shared/ui/core/format';
import { describe, expect, it } from 'vitest';

const SECONDS = 185;
const FRACTIONAL = 215.9;

describe('format', () => {
  it('formats a length as minutes and seconds', () => {
    expect(formatDuration(SECONDS)).toBe('3:05');
    expect(formatDuration(FRACTIONAL)).toBe('3:35');
    expect(formatDuration(-1)).toBe('0:00');
  });
});
