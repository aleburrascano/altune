import { describe, expect, it } from 'vitest';
import { numberOf, textOrNull } from '@shared/apiClient';
import { reconnectDelayMs, retryAfterMs } from '@features/download/core/stream';
import { namedCases } from '@features/download/__tests__/sharedCases';

describe('reconnectDelayMs: the cases shared with the Swift app', () => {
  it.each(namedCases('stream.json', 'reconnectDelay'))('%s', (_name, test) => {
    expect(
      reconnectDelayMs(
        numberOf(test['attempt'], 'attempt'),
        numberOf(test['minimumMs'], 'minimumMs'),
        numberOf(test['random'], 'random'),
      ),
    ).toBe(numberOf(test['expectMs'], 'expectMs'));
  });
});

describe('retryAfterMs: the cases shared with the Swift app', () => {
  it.each(namedCases('stream.json', 'retryAfter'))('%s', (_name, test) => {
    expect(
      retryAfterMs(textOrNull(test['header'], 'header'), numberOf(test['nowMs'], 'nowMs')),
    ).toBe(numberOf(test['expectMs'], 'expectMs'));
  });
});
