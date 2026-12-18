import { acquisitionStatusText } from '@shared/ui/core/acquisitionText';
import { describe, expect, it } from 'vitest';

describe('acquisitionStatusText', () => {
  it.each([
    ['pending', 'Downloading…'],
    ['failed', 'Download failed'],
    ['ready', 'In library'],
    ['unknown', 'In library'],
  ] as const)('words %j as %j, reading an unknown status as in the library', (status, text) => {
    expect(acquisitionStatusText(status)).toBe(text);
  });
});
