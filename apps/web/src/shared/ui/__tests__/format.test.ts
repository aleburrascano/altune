import { failureText } from '@shared/ui/core/failureText';
import { countLabel, formatDuration } from '@shared/ui/core/format';
import { describe, expect, it } from 'vitest';

const SECONDS = 185;
const FRACTIONAL = 215.9;
const MANY = 3;

describe('format', () => {
  it('formats a length as minutes and seconds', () => {
    expect(formatDuration(SECONDS)).toBe('3:05');
    expect(formatDuration(FRACTIONAL)).toBe('3:35');
    expect(formatDuration(-1)).toBe('0:00');
  });

  it('pluralises a count', () => {
    expect(countLabel(1, 'track')).toBe('1 track');
    expect(countLabel(0, 'track')).toBe('0 tracks');
    expect(countLabel(MANY, 'album')).toBe('3 albums');
  });

  it('words a failure with what happened and what to do next', () => {
    expect(failureText('save', 'offline')).toBe(
      "Couldn't save. You seem to be offline. Try again.",
    );
    expect(failureText('load', 'unknown')).toBe("Couldn't load. Something went wrong. Try again.");
  });
});
