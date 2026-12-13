import { formatBytes, formatDate, formatDuration } from '@shared/ui/core/format';
import { describe, expect, it } from 'vitest';

const SECONDS = 185;
const FRACTIONAL = 215.9;
const SMALL = 512;
const KILO = 48_200;
const MEGA = 4_250_000;
const GIGA = 2_300_000_000;

describe('format', () => {
  it('formats a length as minutes and seconds', () => {
    expect(formatDuration(SECONDS)).toBe('3:05');
    expect(formatDuration(FRACTIONAL)).toBe('3:35');
    expect(formatDuration(-1)).toBe('0:00');
  });

  it('formats a server date by day, and hands back text that is not a date', () => {
    expect(formatDate('2026-03-05T12:00:00Z')).toBe('Mar 5, 2026');
    expect(formatDate('not a date')).toBe('not a date');
  });

  it('formats a stored size in the largest unit that fits', () => {
    expect(formatBytes(SMALL)).toBe('512 byte');
    expect(formatBytes(KILO)).toBe('48.2 kB');
    expect(formatBytes(MEGA)).toBe('4.3 MB');
    expect(formatBytes(GIGA)).toBe('2.3 GB');
  });
});
